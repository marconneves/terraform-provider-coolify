package project_environment_test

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

func newEnvironmentMock(t *testing.T) (*tests.MockCoolify, *recorder) {
	m := tests.NewMockCoolify(t)
	rec := &recorder{bodies: map[string][]map[string]any{}}
	envs := m.Collection("environments")
	find := func(project, nameOrUUID string) map[string]any {
		for _, v := range envs {
			e := tests.As[map[string]any](v)
			if e["project_uuid"] == project && (e["uuid"] == nameOrUUID || e["name"] == nameOrUUID) {
				return e
			}
		}
		return nil
	}
	view := func(e map[string]any) map[string]any {
		return map[string]any{
			"id": e["id"], "uuid": e["uuid"], "name": e["name"], "description": e["description"], "project_id": 3,
			"created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
		}
	}
	m.Handle("POST", "/api/v1/projects/{uuid}/environments", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		if find(r.Vars["uuid"], tests.As[string](r.Body["name"])) != nil {
			return 409, map[string]any{"message": "Environment with this name already exists."}
		}
		envs["e1"] = map[string]any{"id": 11, "uuid": "e1", "name": r.Body["name"], "description": nil, "project_uuid": r.Vars["uuid"]}
		return 201, map[string]any{"uuid": "e1"}
	})
	m.Handle("GET", "/api/v1/projects/{uuid}/{env}", func(r *tests.MockRequest) (int, any) {
		if e := find(r.Vars["uuid"], r.Vars["env"]); e != nil {
			return 200, view(e)
		}
		return 404, map[string]any{"message": "Environment not found."}
	})
	m.Handle("PATCH", "/api/v1/projects/{uuid}/environments/{env}", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		e := find(r.Vars["uuid"], r.Vars["env"])
		if e == nil {
			return 404, map[string]any{"message": "Environment not found."}
		}
		tests.Merge(e, r.Body)
		return 200, map[string]any{"uuid": e["uuid"], "name": e["name"], "description": e["description"]}
	})
	m.Handle("DELETE", "/api/v1/projects/{uuid}/environments/{env}", func(r *tests.MockRequest) (int, any) {
		e := find(r.Vars["uuid"], r.Vars["env"])
		if e == nil {
			return 404, map[string]any{"message": "Environment not found."}
		}
		delete(envs, tests.As[string](e["uuid"]))
		return 200, map[string]any{"message": "Environment deleted."}
	})
	return m, rec
}

func environmentConfig(name, description string) string {
	desc := ""
	if description != "" {
		desc = fmt.Sprintf("description = %q", description)
	}
	return fmt.Sprintf(`
resource "coolify_project_environment" "test" {
  project_uuid = "p1"
  name         = %q
  %s
}
`, name, desc)
}

func TestEnvironmentResourceMock(t *testing.T) {
	m, rec := newEnvironmentMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if !m.Called("DELETE /api/v1/projects/p1/environments/e1") {
				return fmt.Errorf("environment was not deleted")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + environmentConfig("staging", "Staging"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_project_environment.test", "id", "e1"),
					resource.TestCheckResourceAttr("coolify_project_environment.test", "project_uuid", "p1"),
					resource.TestCheckResourceAttr("coolify_project_environment.test", "name", "staging"),
					resource.TestCheckResourceAttr("coolify_project_environment.test", "description", "Staging"),
					func(*terraform.State) error {
						if body := rec.last("POST /api/v1/projects/p1/environments"); len(body) != 1 || body["name"] != "staging" {
							return fmt.Errorf("unexpected create body: %v", body)
						}
						if body := rec.last("PATCH /api/v1/projects/p1/environments/e1"); len(body) != 1 || body["description"] != "Staging" {
							return fmt.Errorf("unexpected description body: %v", body)
						}
						return nil
					},
				),
			},
			{
				Config: m.ProviderConfig() + environmentConfig("preview", "Staging"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_project_environment.test", "id", "e1"),
					resource.TestCheckResourceAttr("coolify_project_environment.test", "name", "preview"),
					func(*terraform.State) error {
						if body := rec.last("PATCH /api/v1/projects/p1/environments/e1"); len(body) != 1 || body["name"] != "preview" {
							return fmt.Errorf("unexpected update body: %v", body)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "coolify_project_environment.test",
				ImportState:       true,
				ImportStateId:     "p1/preview",
				ImportStateVerify: true,
			},
			{
				ResourceName:      "coolify_project_environment.test",
				ImportState:       true,
				ImportStateId:     "p1/e1",
				ImportStateVerify: true,
			},
		},
	})
}

func TestEnvironmentResourceMockNoDescription(t *testing.T) {
	m, rec := newEnvironmentMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + environmentConfig("dev", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_project_environment.test", "description", ""),
					func(*terraform.State) error {
						if rec.last("PATCH /api/v1/projects/p1/environments/e1") != nil {
							return fmt.Errorf("no PATCH expected without a description")
						}
						return nil
					},
				),
			},
		},
	})
}
