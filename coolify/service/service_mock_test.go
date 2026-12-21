package service_test

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

// serviceMock is a fake Coolify with the service and service env endpoints,
// shaped like the 4.8 OpenAPI document (plus status/applications/databases,
// which GET /services/{uuid} returns).
type serviceMock struct {
	*tests.MockCoolify
	mu       sync.Mutex
	services map[string]map[string]any
	envs     map[string][]map[string]any // service uuid -> envs
	bodies   map[string][]map[string]any // "METHOD path" -> request bodies
	queries  map[string][]map[string][]string
	nextEnv  int
}

func (m *serviceMock) record(r *tests.MockRequest) {
	m.mu.Lock()
	defer m.mu.Unlock()
	call := r.Method + " " + r.Path
	m.bodies[call] = append(m.bodies[call], r.Body)
	m.queries[call] = append(m.queries[call], r.Query)
}

func (m *serviceMock) lastBody(call string) map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.bodies[call]
	if len(b) == 0 {
		return nil
	}
	return b[len(b)-1]
}

func (m *serviceMock) count(call string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.bodies[call])
}

func newServiceMock(t *testing.T) *serviceMock {
	m := &serviceMock{
		MockCoolify: tests.NewMockCoolify(t),
		services:    map[string]map[string]any{},
		envs:        map[string][]map[string]any{},
		bodies:      map[string][]map[string]any{},
		queries:     map[string][]map[string][]string{},
	}

	m.Handle("POST", "/api/v1/services", func(r *tests.MockRequest) (int, any) {
		m.record(r)
		m.mu.Lock()
		defer m.mu.Unlock()
		uuid := "s1"
		svc := map[string]any{
			"id": 1, "uuid": uuid, "name": "service-generated", "description": nil,
			"environment_id": 3, "server_id": 2, "destination_id": 4, "destination_type": "App\\Models\\StandaloneDocker",
			"connect_to_docker_network":         false,
			"is_container_label_escape_enabled": true,
			"service_type":                      nil,
			"status":                            "exited",
			"applications":                      []any{},
			"databases":                         []any{},
		}
		for _, k := range []string{"name", "description", "connect_to_docker_network", "is_container_label_escape_enabled"} {
			if v, ok := r.Body[k]; ok {
				svc[k] = v
			}
		}
		if raw, ok := r.Body["docker_compose_raw"].(string); ok {
			decoded, err := base64.StdEncoding.DecodeString(raw)
			if err != nil {
				return 422, map[string]any{"message": "Validation failed.", "errors": map[string]any{"docker_compose_raw": []string{"The docker_compose_raw should be base64 encoded."}}}
			}
			svc["docker_compose_raw"] = string(decoded)
		}
		if typ, ok := r.Body["type"].(string); ok {
			svc["service_type"] = typ
			svc["docker_compose_raw"] = "services:\n  " + typ + ":\n    image: " + typ + "/" + typ + "\n"
			app := map[string]any{"uuid": "a1", "name": typ, "human_name": "App", "fqdn": nil, "status": "exited", "image": typ + "/" + typ}
			if urls, ok := r.Body["urls"].([]any); ok {
				for _, u := range urls {
					item := tests.As[map[string]any](u)
					if item["name"] == typ {
						app["fqdn"] = item["url"]
					}
				}
			}
			svc["applications"] = []any{app}
			svc["databases"] = []any{map[string]any{"uuid": "d1", "name": typ + "-db", "human_name": nil, "status": "exited", "image": "postgres:16"}}
		}
		m.services[uuid] = svc
		return 201, map[string]any{"uuid": uuid, "domains": []string{}}
	})
	m.Handle("GET", "/api/v1/services/{uuid}", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if svc, ok := m.services[r.Vars["uuid"]]; ok {
			return 200, svc
		}
		return 404, map[string]any{"message": "Service not found."}
	})
	m.Handle("PATCH", "/api/v1/services/{uuid}", func(r *tests.MockRequest) (int, any) {
		m.record(r)
		m.mu.Lock()
		defer m.mu.Unlock()
		svc, ok := m.services[r.Vars["uuid"]]
		if !ok {
			return 404, map[string]any{"message": "Service not found."}
		}
		for k, v := range r.Body {
			switch k {
			case "docker_compose_raw":
				decoded, err := base64.StdEncoding.DecodeString(tests.As[string](v))
				if err != nil {
					return 422, map[string]any{"message": "docker_compose_raw should be base64 encoded."}
				}
				svc[k] = string(decoded)
			case "urls":
				apps, _ := svc["applications"].([]any)
				for _, u := range tests.As[[]any](v) {
					item := tests.As[map[string]any](u)
					for _, a := range apps {
						app := tests.As[map[string]any](a)
						if app["name"] == item["name"] {
							app["fqdn"] = item["url"]
						}
					}
				}
			case "force_domain_override":
			default:
				svc[k] = v
			}
		}
		return 200, map[string]any{"uuid": r.Vars["uuid"], "domains": []string{}}
	})
	m.Handle("DELETE", "/api/v1/services/{uuid}", func(r *tests.MockRequest) (int, any) {
		m.record(r)
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.services, r.Vars["uuid"])
		return 200, map[string]any{"message": "Service deletion request queued."}
	})
	for _, action := range []string{"start", "restart"} {
		m.Handle("POST", "/api/v1/services/{uuid}/"+action, func(r *tests.MockRequest) (int, any) {
			m.record(r)
			return 200, map[string]any{"message": "Service " + action + " request queued.", "activity_id": 7}
		})
	}

	m.Handle("GET", "/api/v1/services/{uuid}/envs", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if _, ok := m.services[r.Vars["uuid"]]; !ok {
			return 404, map[string]any{"message": "Service not found."}
		}
		out := m.envs[r.Vars["uuid"]]
		if out == nil {
			out = []map[string]any{}
		}
		return 200, out
	})
	m.Handle("PATCH", "/api/v1/services/{uuid}/envs/bulk", func(r *tests.MockRequest) (int, any) {
		m.record(r)
		m.mu.Lock()
		defer m.mu.Unlock()
		uuid := r.Vars["uuid"]
		for _, item := range tests.As[[]any](r.Body["data"]) {
			kv := tests.As[map[string]any](item)
			m.upsertEnv(uuid, kv)
		}
		return 201, m.envs[uuid]
	})
	m.Handle("DELETE", "/api/v1/services/{uuid}/envs/{env_uuid}", func(r *tests.MockRequest) (int, any) {
		m.record(r)
		m.mu.Lock()
		defer m.mu.Unlock()
		uuid := r.Vars["uuid"]
		kept := []map[string]any{}
		for _, e := range m.envs[uuid] {
			if e["uuid"] != r.Vars["env_uuid"] {
				kept = append(kept, e)
			}
		}
		m.envs[uuid] = kept
		return 200, map[string]any{"message": "Environment variable deleted."}
	})
	return m
}

// upsertEnv creates or updates an env by key; the caller holds m.mu.
func (m *serviceMock) upsertEnv(serviceUUID string, kv map[string]any) map[string]any {
	for _, e := range m.envs[serviceUUID] {
		if e["key"] == kv["key"] {
			for k, v := range kv {
				e[k] = v
			}
			return e
		}
	}
	m.nextEnv++
	e := map[string]any{
		"id": m.nextEnv, "uuid": fmt.Sprintf("e%d", m.nextEnv), "resourceable_type": "App\\Models\\Service",
		"is_literal": false, "is_multiline": false, "is_preview": false, "is_runtime": true, "is_buildtime": true,
		"is_shared": false, "is_shown_once": false, "comment": nil,
	}
	for k, v := range kv {
		e[k] = v
	}
	m.envs[serviceUUID] = append(m.envs[serviceUUID], e)
	return e
}

func (m *serviceMock) envKeys(serviceUUID string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := []string{}
	for _, e := range m.envs[serviceUUID] {
		keys = append(keys, fmt.Sprintf("%s=%s", e["key"], e["value"]))
	}
	sort.Strings(keys)
	return keys
}

func check(fn func() error) resource.TestCheckFunc {
	return func(*terraform.State) error { return fn() }
}

func sortedBodyKeys(body map[string]any) string {
	keys := []string{}
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

const composeV1 = "services:\n  web:\n    image: nginx:1.27\n"
const composeV2 = "services:\n  web:\n    image: nginx:1.28\n"

func customServiceConfig(m *serviceMock, description, compose, envs, extra string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_service" "test" {
  name               = "web"
  description        = %q
  project_uuid       = "p1"
  server_uuid        = "srv1"
  environment_name   = "production"
  docker_compose_raw = %q
  redeploy_on_update = true

  environment_variables = {
%s
  }
%s
}
`, description, compose, envs, extra)
}

func TestServiceResourceCustomComposeMock(t *testing.T) {
	m := newServiceMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			q := m.queries["DELETE /api/v1/services/s1"]
			if len(q) != 1 {
				return fmt.Errorf("expected one DELETE of the service, got %d", len(q))
			}
			if got := strings.Join(q[0]["delete_volumes"], ""); got != "true" {
				return fmt.Errorf("delete_volumes query = %q, want true", got)
			}
			if _, ok := q[0]["delete_configurations"]; ok {
				return fmt.Errorf("unset delete_configurations must not be sent")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: customServiceConfig(m, "d1", composeV1, `    A = "1"
    B = "2"`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service.test", "id", "s1"),
					resource.TestCheckResourceAttr("coolify_service.test", "name", "web"),
					resource.TestCheckResourceAttr("coolify_service.test", "docker_compose_raw", composeV1),
					resource.TestCheckResourceAttr("coolify_service.test", "status", "exited"),
					resource.TestCheckResourceAttr("coolify_service.test", "environment_variables.A", "1"),
					resource.TestCheckNoResourceAttr("coolify_service.test", "type"),
					check(func() error {
						body := m.lastBody("POST /api/v1/services")
						want := base64.StdEncoding.EncodeToString([]byte(composeV1))
						if body["docker_compose_raw"] != want {
							return fmt.Errorf("docker_compose_raw must be base64, got %v", body["docker_compose_raw"])
						}
						if got := sortedBodyKeys(body); got != "description,docker_compose_raw,environment_name,name,project_uuid,server_uuid" {
							return fmt.Errorf("create body keys = %s", got)
						}
						if got := strings.Join(m.envKeys("s1"), " "); got != "A=1 B=2" {
							return fmt.Errorf("envs after create = %s", got)
						}
						if m.count("POST /api/v1/services/s1/start") != 0 {
							return fmt.Errorf("start must not be called without instant_deploy")
						}
						return nil
					}),
				),
			},
			{
				// Change description, compose and envs (B removed, A changed, C added).
				Config: customServiceConfig(m, "d2", composeV2, `    A = "10"
    C = "3"`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service.test", "description", "d2"),
					resource.TestCheckResourceAttr("coolify_service.test", "docker_compose_raw", composeV2),
					resource.TestCheckResourceAttr("coolify_service.test", "environment_variables.%", "2"),
					check(func() error {
						body := m.lastBody("PATCH /api/v1/services/s1")
						if got := sortedBodyKeys(body); got != "description,docker_compose_raw" {
							return fmt.Errorf("PATCH body keys = %s, want only the changed fields", got)
						}
						if body["docker_compose_raw"] != base64.StdEncoding.EncodeToString([]byte(composeV2)) {
							return fmt.Errorf("PATCH docker_compose_raw must be base64")
						}
						if got := strings.Join(m.envKeys("s1"), " "); got != "A=10 C=3" {
							return fmt.Errorf("envs after update = %s", got)
						}
						if m.count("DELETE /api/v1/services/s1/envs/e2") != 1 {
							return fmt.Errorf("removed env B must be deleted")
						}
						if m.count("POST /api/v1/services/s1/restart") != 1 {
							return fmt.Errorf("redeploy_on_update must restart the service with POST once")
						}
						return nil
					}),
				),
			},
			{
				// Only provider-side fields change: no PATCH and no restart.
				Config: customServiceConfig(m, "d2", composeV2, `    A = "10"
    C = "3"`, "  delete_volumes = true"),
				Check: check(func() error {
					if n := m.count("PATCH /api/v1/services/s1"); n != 1 {
						return fmt.Errorf("expected no new PATCH (empty update), got %d PATCHes in total", n)
					}
					if n := m.count("POST /api/v1/services/s1/restart"); n != 1 {
						return fmt.Errorf("expected no new restart, got %d in total", n)
					}
					return nil
				}),
			},
			{
				ResourceName:      "coolify_service.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"project_uuid", "server_uuid", "environment_name", "redeploy_on_update",
					"environment_variables", "environment_variables.%", "environment_variables.A", "environment_variables.C",
					"delete_volumes",
				},
			},
		},
	})
}

func TestServiceResourceOneClickMock(t *testing.T) {
	m := newServiceMock(t)
	config := func(url string) string {
		return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_service" "test" {
  type             = "plausible"
  project_uuid     = "p1"
  server_uuid      = "srv1"
  environment_uuid = "env1"
  instant_deploy   = true

  urls = {
    plausible = %q
  }

  environment_variables = {
    DISABLE_REGISTRATION = "true"
  }
}
`, url)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("https://a.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service.test", "type", "plausible"),
					resource.TestCheckResourceAttr("coolify_service.test", "service_type", "plausible"),
					resource.TestCheckResourceAttr("coolify_service.test", "name", "service-generated"),
					resource.TestCheckResourceAttr("coolify_service.test", "urls.plausible", "https://a.example.com"),
					resource.TestCheckNoResourceAttr("coolify_service.test", "docker_compose_raw"),
					check(func() error {
						body := m.lastBody("POST /api/v1/services")
						if got := sortedBodyKeys(body); got != "environment_uuid,project_uuid,server_uuid,type,urls" {
							return fmt.Errorf("create body keys = %s (instant_deploy must wait for the envs)", got)
						}
						if m.count("PATCH /api/v1/services/s1/envs/bulk") != 1 {
							return fmt.Errorf("envs must be applied with one bulk call")
						}
						if m.count("POST /api/v1/services/s1/start") != 1 {
							return fmt.Errorf("the service must be started (POST) after the envs")
						}
						return nil
					}),
				),
			},
			{
				Config: config("https://b.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service.test", "urls.plausible", "https://b.example.com"),
					check(func() error {
						body := m.lastBody("PATCH /api/v1/services/s1")
						if got := sortedBodyKeys(body); got != "urls" {
							return fmt.Errorf("PATCH body keys = %s, want urls only", got)
						}
						if m.count("POST /api/v1/services/s1/restart") != 0 {
							return fmt.Errorf("no restart without redeploy_on_update")
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      "coolify_service.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"project_uuid", "server_uuid", "environment_uuid", "instant_deploy",
					"urls", "urls.%", "urls.plausible",
					"environment_variables", "environment_variables.%", "environment_variables.DISABLE_REGISTRATION",
				},
			},
		},
	})
}

func TestServiceDataSourceMock(t *testing.T) {
	m := newServiceMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + `
resource "coolify_service" "test" {
  type             = "plausible"
  project_uuid     = "p1"
  server_uuid      = "srv1"
  environment_name = "production"
  urls = {
    plausible = "https://a.example.com"
  }
}

data "coolify_service" "test" {
  id = coolify_service.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.coolify_service.test", "name", "service-generated"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "service_type", "plausible"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "status", "exited"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "server_id", "2"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "environment_id", "3"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "applications.#", "1"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "applications.0.uuid", "a1"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "applications.0.fqdn", "https://a.example.com"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "databases.#", "1"),
					resource.TestCheckResourceAttr("data.coolify_service.test", "databases.0.image", "postgres:16"),
				),
			},
		},
	})
}

func TestServiceResourceRemovedOutsideMock(t *testing.T) {
	m := newServiceMock(t)
	config := customServiceConfig(m, "d1", composeV1, `    A = "1"`, "")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				// Deleted outside Terraform: Read drops it and the plan recreates it.
				PreConfig: func() {
					m.mu.Lock()
					delete(m.services, "s1")
					m.mu.Unlock()
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
