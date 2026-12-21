package project_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

func newProjectMock(t *testing.T) *tests.MockCoolify {
	m := tests.NewMockCoolify(t)
	projects := m.Collection("projects")
	m.Handle("POST", "/api/v1/projects", func(r *tests.MockRequest) (int, any) {
		p := tests.Merge(map[string]any{"uuid": "p1", "id": 1, "environments": []any{}}, r.Body)
		projects["p1"] = p
		return 201, map[string]any{"uuid": "p1"}
	})
	m.Handle("GET", "/api/v1/projects/{uuid}", func(r *tests.MockRequest) (int, any) {
		if p, ok := projects[r.Vars["uuid"]]; ok {
			return 200, p
		}
		return 404, map[string]any{"message": "Project not found."}
	})
	m.Handle("PATCH", "/api/v1/projects/{uuid}", func(r *tests.MockRequest) (int, any) {
		p := tests.As[map[string]any](projects[r.Vars["uuid"]])
		tests.Merge(p, r.Body)
		return 201, p
	})
	m.Handle("DELETE", "/api/v1/projects/{uuid}", func(r *tests.MockRequest) (int, any) {
		delete(projects, r.Vars["uuid"])
		return 200, map[string]any{"message": "Project deleted."}
	})
	return m
}

func TestProjectResourceMock(t *testing.T) {
	m := newProjectMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + testAccProjectResourceConfig("p", "d1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_project.test", "id", "p1"),
					resource.TestCheckResourceAttr("coolify_project.test", "description", "d1"),
				),
			},
			{
				Config: m.ProviderConfig() + testAccProjectResourceConfig("p", "d2"),
				Check:  resource.TestCheckResourceAttr("coolify_project.test", "description", "d2"),
			},
			{ResourceName: "coolify_project.test", ImportState: true, ImportStateVerify: true},
		},
	})
}
