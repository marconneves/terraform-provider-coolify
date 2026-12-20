package application_dockerfile_test

import (
	"encoding/base64"
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_common/apptest"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

const dockerfileV1 = "FROM nginx:alpine\nEXPOSE 80\n"
const dockerfileV2 = "FROM nginx:1.27-alpine\nEXPOSE 80\n"

func dockerfileConfig(m *apptest.Apps, dockerfile, memory string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_application_dockerfile" "test" {
  name             = "static-site"
  project_uuid     = "p1"
  server_uuid      = "s1"
  environment_name = "production"
  dockerfile       = %q
  ports_exposes    = "80"
  limits_memory    = %q

  redeploy_on_update  = true
  wait_for_deployment = true

  environment_variables = { GREETING = "hello" }
}
`, dockerfile, memory)
}

func check(f func() error) resource.TestCheckFunc {
	return func(*terraform.State) error { return f() }
}

func TestApplicationDockerfileResourceMock(t *testing.T) {
	m := apptest.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if m.App("app1") != nil {
				return fmt.Errorf("application app1 still exists")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: dockerfileConfig(m, dockerfileV1, "256M"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_dockerfile.test", "id", "app1"),
					resource.TestCheckResourceAttr("coolify_application_dockerfile.test", "dockerfile", dockerfileV1),
					resource.TestCheckResourceAttr("coolify_application_dockerfile.test", "limits_memory", "256M"),
					resource.TestCheckResourceAttr("coolify_application_dockerfile.test", "health_check_path", "/"),
					check(func() error {
						body := m.LastRequest("POST /api/v1/applications/dockerfile")
						want := map[string]any{
							"project_uuid": "p1", "server_uuid": "s1", "environment_name": "production",
							"name": "static-site", "ports_exposes": "80", "limits_memory": "256M",
							"dockerfile": base64.StdEncoding.EncodeToString([]byte(dockerfileV1)),
						}
						if !reflect.DeepEqual(body, want) {
							return fmt.Errorf("create body = %v, want %v", body, want)
						}
						if m.Called("POST /api/v1/applications/app1/start") {
							return fmt.Errorf("deployed without instant_deploy")
						}
						return nil
					}),
				),
			},
			{
				Config: dockerfileConfig(m, dockerfileV2, "256M"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_dockerfile.test", "dockerfile", dockerfileV2),
					check(func() error {
						body := m.LastRequest("PATCH /api/v1/applications/app1")
						want := map[string]any{"dockerfile": base64.StdEncoding.EncodeToString([]byte(dockerfileV2))}
						if !reflect.DeepEqual(body, want) {
							return fmt.Errorf("update body = %v, want %v", body, want)
						}
						if m.App("app1")["dockerfile"] != dockerfileV2 {
							return fmt.Errorf("stored dockerfile = %v", m.App("app1")["dockerfile"])
						}
						if !m.Called("POST /api/v1/applications/app1/start") {
							return fmt.Errorf("no redeploy after a Dockerfile change")
						}
						if d := m.LastDeployment(); m.Polls(d) != 2 {
							return fmt.Errorf("deployment %s polled %d times, want 2", d, m.Polls(d))
						}
						if m.Called("PATCH /api/v1/applications/app1/envs/bulk") && len(m.Requests("PATCH /api/v1/applications/app1/envs/bulk")) != 1 {
							return fmt.Errorf("envs were sent again although unchanged")
						}
						return nil
					}),
				),
			},
			{
				Config: dockerfileConfig(m, dockerfileV2, "512M"),
				Check: check(func() error {
					body := m.LastRequest("PATCH /api/v1/applications/app1")
					if want := map[string]any{"limits_memory": "512M"}; !reflect.DeepEqual(body, want) {
						return fmt.Errorf("update body = %v, want %v", body, want)
					}
					return nil
				}),
			},
			{
				ResourceName:      "coolify_application_dockerfile.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"project_uuid", "server_uuid", "environment_name", "environment_variables",
					"redeploy_on_update", "wait_for_deployment",
				},
			},
		},
	})
}
