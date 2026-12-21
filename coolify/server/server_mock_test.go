package server_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

type recorder struct {
	mu     sync.Mutex
	bodies map[string][]map[string]any
}

func (r *recorder) add(req *tests.MockRequest) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := req.Method + " " + req.Path
	r.bodies[k] = append(r.bodies[k], req.Body)
}

func (r *recorder) last(k string) map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.bodies[k]) == 0 {
		return nil
	}
	return r.bodies[k][len(r.bodies[k])-1]
}

func mockServerJSON(uuid string, s map[string]any) map[string]any {
	settings := map[string]any{
		"id": 1, "server_id": 1, "is_reachable": true, "is_usable": true, "is_build_server": s["is_build_server"],
		"concurrent_builds": 2, "dynamic_timeout": 3600, "docker_cleanup_frequency": "0 0 * * *",
		"server_timezone": "UTC", "metrics_token": "", "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
	}
	return map[string]any{
		"id": 1, "uuid": uuid, "name": s["name"], "description": s["description"], "ip": s["ip"], "port": s["port"],
		"user": s["user"], "private_key_id": 7, "team_id": 0, "proxy": map[string]any{"type": "TRAEFIK", "status": "running"},
		"proxy_type": s["proxy_type"], "settings": settings,
		"created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
	}
}

func newServerMock(t *testing.T) (*tests.MockCoolify, *recorder) {
	m := tests.NewMockCoolify(t)
	rec := &recorder{bodies: map[string][]map[string]any{}}
	servers := m.Collection("servers")
	m.Handle("GET", "/api/v1/security/keys", func(r *tests.MockRequest) (int, any) {
		return 200, []any{map[string]any{
			"id": 7, "uuid": "key1", "name": "k", "description": "", "private_key": "x", "is_git_related": false,
			"team_id": 0, "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
		}}
	})
	m.Handle("POST", "/api/v1/servers", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		s := tests.Merge(map[string]any{}, r.Body)
		if s["proxy_type"] == nil {
			s["proxy_type"] = "traefik"
		}
		servers["srv1"] = s
		return 201, map[string]any{"uuid": "srv1"}
	})
	m.Handle("GET", "/api/v1/servers", func(r *tests.MockRequest) (int, any) {
		out := []any{}
		for uuid, s := range servers {
			out = append(out, mockServerJSON(uuid, tests.As[map[string]any](s)))
		}
		return 200, out
	})
	m.Handle("GET", "/api/v1/servers/{uuid}", func(r *tests.MockRequest) (int, any) {
		if s, ok := servers[r.Vars["uuid"]]; ok {
			return 200, mockServerJSON(r.Vars["uuid"], tests.As[map[string]any](s))
		}
		return 404, map[string]any{"message": "Server not found."}
	})
	m.Handle("PATCH", "/api/v1/servers/{uuid}", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		s := tests.As[map[string]any](servers[r.Vars["uuid"]])
		tests.Merge(s, r.Body)
		if r.Body["server_role"] == "both" {
			s["is_build_server"] = false
		}
		return 201, map[string]any{"uuid": r.Vars["uuid"]}
	})
	m.Handle("DELETE", "/api/v1/servers/{uuid}", func(r *tests.MockRequest) (int, any) {
		delete(servers, r.Vars["uuid"])
		return 200, map[string]any{"message": "Server deleted."}
	})
	return m, rec
}

func serverConfig(extra string) string {
	return fmt.Sprintf(`
resource "coolify_server" "test" {
  name             = "srv"
  description      = "d"
  ip               = "10.0.0.1"
  port             = 22
  user             = "root"
  private_key_uuid = "key1"
  %s
}
`, extra)
}

func TestServerResourceMock(t *testing.T) {
	m, rec := newServerMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if !m.Called("DELETE /api/v1/servers/srv1") {
				return fmt.Errorf("server was not deleted")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				// Without the new attributes: computed values come from the API.
				Config: m.ProviderConfig() + serverConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_server.test", "id", "srv1"),
					resource.TestCheckResourceAttr("coolify_server.test", "proxy_type", "traefik"),
					resource.TestCheckResourceAttr("coolify_server.test", "is_build_server", "false"),
					resource.TestCheckNoResourceAttr("coolify_server.test", "instant_validate"),
					func(*terraform.State) error {
						body := rec.last("POST /api/v1/servers")
						if _, ok := body["proxy_type"]; ok {
							return fmt.Errorf("proxy_type must not be sent when unset: %v", body)
						}
						if body["is_build_server"] != false || body["instant_validate"] != false || body["private_key_uuid"] != "key1" {
							return fmt.Errorf("unexpected create body: %v", body)
						}
						return nil
					},
				),
			},
			{
				Config: m.ProviderConfig() + serverConfig(`proxy_type = "caddy"
  is_build_server = true
  instant_validate = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_server.test", "proxy_type", "caddy"),
					resource.TestCheckResourceAttr("coolify_server.test", "is_build_server", "true"),
					resource.TestCheckResourceAttr("coolify_server.test", "instant_validate", "true"),
					func(*terraform.State) error {
						body := rec.last("PATCH /api/v1/servers/srv1")
						if len(body) != 3 || body["proxy_type"] != "caddy" || body["is_build_server"] != true || body["instant_validate"] != true {
							return fmt.Errorf("unexpected update body: %v", body)
						}
						return nil
					},
				),
			},
			{
				// is_build_server = false is sent as the "both" server role.
				Config: m.ProviderConfig() + serverConfig(`proxy_type = "caddy"
  is_build_server = false
  instant_validate = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_server.test", "is_build_server", "false"),
					func(*terraform.State) error {
						body := rec.last("PATCH /api/v1/servers/srv1")
						if len(body) != 1 || body["server_role"] != "both" {
							return fmt.Errorf("unexpected update body: %v", body)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            "coolify_server.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"instant_validate"},
			},
		},
	})
}

func TestServerResourceMockCreateWithOptions(t *testing.T) {
	m, rec := newServerMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + serverConfig(`proxy_type = "none"
  is_build_server = true
  instant_validate = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_server.test", "proxy_type", "none"),
					resource.TestCheckResourceAttr("coolify_server.test", "is_build_server", "true"),
					func(*terraform.State) error {
						body := rec.last("POST /api/v1/servers")
						if body["proxy_type"] != "none" || body["is_build_server"] != true || body["instant_validate"] != true {
							return fmt.Errorf("unexpected create body: %v", body)
						}
						return nil
					},
				),
			},
			{
				// Deleted outside Terraform: Read drops it and the plan recreates it.
				PreConfig:          func() { delete(m.Collection("servers"), "srv1") },
				Config:             m.ProviderConfig() + serverConfig(`proxy_type = "none"`),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestServersDataSourceMock(t *testing.T) {
	m, _ := newServerMock(t)
	m.Collection("servers")["srv9"] = map[string]any{
		"name": "edge", "description": nil, "ip": "10.0.0.9", "port": 2222, "user": "ubuntu", "is_build_server": true, "proxy_type": nil,
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + `data "coolify_servers" "all" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.#", "1"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.id", "srv9"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.name", "edge"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.ip", "10.0.0.9"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.port", "2222"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.user", "ubuntu"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.proxy_type", "traefik"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.is_reachable", "true"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.is_usable", "true"),
					resource.TestCheckResourceAttr("data.coolify_servers.all", "servers.0.is_build_server", "true"),
					resource.TestCheckNoResourceAttr("data.coolify_servers.all", "servers.0.description"),
				),
			},
		},
	})
}
