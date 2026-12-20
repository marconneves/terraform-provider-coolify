package service_env_test

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

type envMock struct {
	*tests.MockCoolify
	mu      sync.Mutex
	envs    []map[string]any
	creates []map[string]any
	patches []map[string]any
	deletes []string
}

func newEnvMock(t *testing.T) *envMock {
	m := &envMock{MockCoolify: tests.NewMockCoolify(t)}
	m.Handle("GET", "/api/v1/services/{uuid}/envs", func(r *tests.MockRequest) (int, any) {
		if r.Vars["uuid"] != "s1" {
			return 404, map[string]any{"message": "Service not found."}
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		out := []map[string]any{
			// A variable managed elsewhere must be ignored.
			{"uuid": "other", "key": "OTHER", "value": "x", "is_literal": false, "is_multiline": false, "is_shown_once": false, "is_runtime": true, "is_buildtime": true},
		}
		return 200, append(out, m.envs...)
	})
	m.Handle("POST", "/api/v1/services/{uuid}/envs", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.creates = append(m.creates, r.Body)
		e := map[string]any{
			"id": 1, "uuid": "e1", "resourceable_type": "App\\Models\\Service",
			"is_literal": false, "is_multiline": false, "is_preview": false, "is_runtime": true, "is_buildtime": true,
			"is_shown_once": false, "comment": nil,
		}
		tests.Merge(e, r.Body)
		m.envs = []map[string]any{e}
		return 201, map[string]any{"uuid": "e1"}
	})
	m.Handle("PATCH", "/api/v1/services/{uuid}/envs", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.patches = append(m.patches, r.Body)
		for _, e := range m.envs {
			if e["key"] == r.Body["key"] {
				tests.Merge(e, r.Body)
				return 201, e
			}
		}
		return 404, map[string]any{"message": "Environment variable not found."}
	})
	m.Handle("DELETE", "/api/v1/services/{uuid}/envs/{env_uuid}", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.deletes = append(m.deletes, r.Vars["env_uuid"])
		m.envs = nil
		return 200, map[string]any{"message": "Environment variable deleted."}
	})
	return m
}

func keys(body map[string]any) string {
	out := []string{}
	for k := range body {
		out = append(out, k)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func envConfig(m *envMock, value, extra string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_service_env" "test" {
  service_uuid = "s1"
  key          = "DATABASE_URL"
  value        = %q
%s
}
`, value, extra)
}

func TestServiceEnvResourceMock(t *testing.T) {
	m := newEnvMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if strings.Join(m.deletes, ",") != "e1" {
				return fmt.Errorf("deletes = %v, want [e1]", m.deletes)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: envConfig(m, "postgres://a", `  is_literal = true
  comment    = "db"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service_env.test", "id", "e1"),
					resource.TestCheckResourceAttr("coolify_service_env.test", "value", "postgres://a"),
					resource.TestCheckResourceAttr("coolify_service_env.test", "is_literal", "true"),
					resource.TestCheckResourceAttr("coolify_service_env.test", "is_multiline", "false"),
					resource.TestCheckResourceAttr("coolify_service_env.test", "is_runtime", "true"),
					resource.TestCheckResourceAttr("coolify_service_env.test", "comment", "db"),
					func(*terraform.State) error {
						if got := keys(m.creates[0]); got != "comment,is_literal,key,value" {
							return fmt.Errorf("create body keys = %s (unset fields must not be sent)", got)
						}
						return nil
					},
				),
			},
			{
				Config: envConfig(m, "postgres://b", `  is_literal   = true
  is_multiline = true
  comment      = "db"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service_env.test", "value", "postgres://b"),
					resource.TestCheckResourceAttr("coolify_service_env.test", "is_multiline", "true"),
					func(*terraform.State) error {
						if len(m.patches) != 1 {
							return fmt.Errorf("expected 1 PATCH, got %d", len(m.patches))
						}
						if got := keys(m.patches[0]); got != "is_multiline,key,value" {
							return fmt.Errorf("PATCH body keys = %s, want key, value and the changed flag", got)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "coolify_service_env.test",
				ImportState:       true,
				ImportStateId:     "s1/e1",
				ImportStateVerify: true,
			},
		},
	})
}

func TestServiceEnvResourceBadImportIDMock(t *testing.T) {
	m := newEnvMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: envConfig(m, "v", "")},
			{
				ResourceName:  "coolify_service_env.test",
				ImportState:   true,
				ImportStateId: "e1",
				ExpectError:   regexp.MustCompile(`Expected "<service_uuid>/<env_uuid>"`),
			},
		},
	})
}
