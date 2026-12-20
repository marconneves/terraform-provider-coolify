package application_dockerimage_test

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_common/apptest"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

func imageConfig(m *apptest.Apps, tag, extra string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_application_dockerimage" "test" {
  name             = "api"
  project_uuid     = "p1"
  server_uuid      = "s1"
  environment_name = "production"

  docker_registry_image_name = "ghcr.io/acme/api"
  docker_registry_image_tag  = %q
  ports_exposes              = "8080"

  instant_deploy      = true
  redeploy_on_update  = true
  wait_for_deployment = true

  environment_variables = { LOG_LEVEL = "info" }
%s
}
`, tag, extra)
}

func check(f func() error) resource.TestCheckFunc {
	return func(*terraform.State) error { return f() }
}

func TestApplicationDockerImageResourceMock(t *testing.T) {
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
				Config: imageConfig(m, "v1", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_dockerimage.test", "id", "app1"),
					resource.TestCheckResourceAttr("coolify_application_dockerimage.test", "docker_registry_image_tag", "v1"),
					resource.TestCheckResourceAttr("coolify_application_dockerimage.test", "deployment_timeout", "15m"),
					resource.TestCheckNoResourceAttr("coolify_application_dockerimage.test", "replicas"),
					check(func() error {
						body := m.LastRequest("POST /api/v1/applications/dockerimage")
						want := map[string]any{
							"project_uuid": "p1", "server_uuid": "s1", "environment_name": "production", "name": "api",
							"docker_registry_image_name": "ghcr.io/acme/api", "docker_registry_image_tag": "v1", "ports_exposes": "8080",
						}
						if !reflect.DeepEqual(body, want) {
							return fmt.Errorf("create body = %v, want %v", body, want)
						}
						if n := m.Count("POST /api/v1/applications/app1/start"); n != 1 {
							return fmt.Errorf("start calls = %d, want 1", n)
						}
						if d := m.LastDeployment(); m.Polls(d) != 2 {
							return fmt.Errorf("deployment %s polled %d times, want 2", d, m.Polls(d))
						}
						return nil
					}),
				),
			},
			{
				Config: imageConfig(m, "v2", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_dockerimage.test", "docker_registry_image_tag", "v2"),
					check(func() error {
						body := m.LastRequest("PATCH /api/v1/applications/app1")
						if want := map[string]any{"docker_registry_image_tag": "v2"}; !reflect.DeepEqual(body, want) {
							return fmt.Errorf("update body = %v, want %v", body, want)
						}
						if n := m.Count("POST /api/v1/applications/app1/restart"); n != 1 {
							return fmt.Errorf("restart calls = %d, want 1", n)
						}
						if d := m.LastDeployment(); m.Polls(d) != 2 {
							return fmt.Errorf("deployment %s polled %d times, want 2", d, m.Polls(d))
						}
						return nil
					}),
				),
			},
			{
				// A provider-only change neither calls PATCH nor redeploys.
				Config: imageConfig(m, "v2", `deployment_timeout = "30m"`),
				Check: check(func() error {
					if n := len(m.Requests("PATCH /api/v1/applications/app1")); n != 1 {
						return fmt.Errorf("PATCH calls = %d, want 1", n)
					}
					if n := m.Count("POST /api/v1/applications/app1/restart"); n != 1 {
						return fmt.Errorf("restart calls = %d, want 1", n)
					}
					return nil
				}),
			},
			{
				ResourceName:      "coolify_application_dockerimage.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"project_uuid", "server_uuid", "environment_name", "environment_variables",
					"instant_deploy", "redeploy_on_update", "wait_for_deployment", "deployment_timeout",
				},
			},
		},
	})
}

func TestApplicationDockerImageResourceMockCoolify48(t *testing.T) {
	m := apptest.New(t)
	m.Coolify47 = false
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: imageConfig(m, "v1", `
  replicas                   = 2
  load_balancer_strategy     = "round_robin"
  is_sticky_session_enabled  = true
  sticky_session_cookie_name = "srv"
  sticky_session_max_age     = 3600
  ip_allowlist               = "10.0.0.0/8"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_dockerimage.test", "replicas", "2"),
					resource.TestCheckResourceAttr("coolify_application_dockerimage.test", "sticky_session_max_age", "3600"),
					check(func() error {
						body := m.LastRequest("POST /api/v1/applications/dockerimage")
						for k, v := range map[string]any{"replicas": float64(2), "load_balancer_strategy": "round_robin", "is_sticky_session_enabled": true, "sticky_session_cookie_name": "srv", "sticky_session_max_age": float64(3600), "ip_allowlist": "10.0.0.0/8"} {
							if body[k] != v {
								return fmt.Errorf("%s = %v, want %v (body %v)", k, body[k], v, body)
							}
						}
						return nil
					}),
				),
			},
			{
				Config: imageConfig(m, "v1", `
  replicas                   = 4
  load_balancer_strategy     = "round_robin"
  is_sticky_session_enabled  = true
  sticky_session_cookie_name = "srv"
  sticky_session_max_age     = 3600
  ip_allowlist               = "10.0.0.0/8"
`),
				Check: check(func() error {
					body := m.LastRequest("PATCH /api/v1/applications/app1")
					if want := map[string]any{"replicas": float64(4)}; !reflect.DeepEqual(body, want) {
						return fmt.Errorf("update body = %v, want %v", body, want)
					}
					if n := m.Count("POST /api/v1/applications/app1/restart"); n != 1 {
						return fmt.Errorf("restart calls = %d, want 1", n)
					}
					return nil
				}),
			},
		},
	})
}

func TestApplicationDockerImageResourceMockCoolify47Rejects48Fields(t *testing.T) {
	m := apptest.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      imageConfig(m, "v1", `replicas = 2`),
				ExpectError: regexp.MustCompile(`This field is not\s+allowed`),
			},
		},
	})
}
