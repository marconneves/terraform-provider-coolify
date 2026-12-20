package application_git_test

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

func gitConfig(m *apptest.Apps, branch, envs, extra string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_application_git" "test" {
  source           = "public"
  project_uuid     = "p1"
  server_uuid      = "s1"
  environment_name = "production"

  git_repository = "https://github.com/coollabsio/coolify-examples"
  git_branch     = %q
  build_pack     = "nixpacks"
  ports_exposes  = "3000"
  domains        = "https://app.example.com"

  health_check_enabled = true
  health_check_path    = "/health"

  instant_deploy      = true
  redeploy_on_update  = true
  wait_for_deployment = true

  environment_variables = %s
%s
}
`, branch, envs, extra)
}

// check runs a Go assertion as a TestCheckFunc.
func check(f func() error) resource.TestCheckFunc {
	return func(*terraform.State) error { return f() }
}

func assertNoKeys(body map[string]any, keys ...string) error {
	for _, k := range keys {
		if _, ok := body[k]; ok {
			return fmt.Errorf("%q must not be sent, body: %v", k, body)
		}
	}
	return nil
}

func TestApplicationGitResourceMock(t *testing.T) {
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
				Config: gitConfig(m, "main", `{ A = "1", B = "2" }`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_git.test", "id", "app1"),
					// Coolify stores owner/repo; the configured URL is kept.
					resource.TestCheckResourceAttr("coolify_application_git.test", "git_repository", "https://github.com/coollabsio/coolify-examples"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "git_commit_sha", "HEAD"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "fqdn", "https://app.example.com"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "is_auto_deploy_enabled", "true"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "deployment_timeout", "15m"),
					resource.TestCheckNoResourceAttr("coolify_application_git.test", "replicas"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "environment_variables.A", "1"),
					check(func() error {
						body := m.LastRequest("POST /api/v1/applications/public")
						want := map[string]any{
							"project_uuid": "p1", "server_uuid": "s1", "environment_name": "production",
							"git_repository": "https://github.com/coollabsio/coolify-examples", "git_branch": "main",
							"build_pack": "nixpacks", "ports_exposes": "3000", "domains": "https://app.example.com",
							"health_check_enabled": true, "health_check_path": "/health",
						}
						if !reflect.DeepEqual(body, want) {
							return fmt.Errorf("create body = %v, want %v", body, want)
						}
						// instant_deploy is replaced by POST /start once the envs exist.
						return assertNoKeys(body, append(apptest.Fields48, "instant_deploy")...)
					}),
					check(func() error {
						if n := m.Count("PATCH /api/v1/applications/app1/envs/bulk"); n != 1 {
							return fmt.Errorf("bulk env calls = %d, want 1", n)
						}
						if n := m.Count("POST /api/v1/applications/app1/start"); n != 1 {
							return fmt.Errorf("start calls = %d, want 1", n)
						}
						// in_progress, then finished.
						if d := m.LastDeployment(); m.Polls(d) != 2 {
							return fmt.Errorf("deployment %s polled %d times, want 2", d, m.Polls(d))
						}
						return nil
					}),
				),
			},
			{
				Config: gitConfig(m, "dev", `{ A = "10" }`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_git.test", "git_branch", "dev"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "environment_variables.%", "1"),
					check(func() error {
						body := m.LastRequest("PATCH /api/v1/applications/app1")
						if want := map[string]any{"git_branch": "dev"}; !reflect.DeepEqual(body, want) {
							return fmt.Errorf("update body = %v, want %v", body, want)
						}
						if !m.Called("DELETE /api/v1/applications/app1/envs/env3-false") {
							return fmt.Errorf("env B was not deleted")
						}
						if n := m.Count("POST /api/v1/applications/app1/start"); n != 2 {
							return fmt.Errorf("start calls = %d, want 2", n)
						}
						if d := m.LastDeployment(); d == "dep4" || m.Polls(d) != 2 {
							return fmt.Errorf("deployment %s polled %d times, want a new one polled 2 times", d, m.Polls(d))
						}
						return nil
					}),
				),
			},
			{
				// Only a provider-side attribute changes: nothing is sent.
				Config: gitConfig(m, "dev", `{ A = "10" }`, `deployment_timeout = "20m"`),
				Check: check(func() error {
					if n := len(m.Requests("PATCH /api/v1/applications/app1")); n != 1 {
						return fmt.Errorf("PATCH calls = %d, want 1", n)
					}
					if n := m.Count("POST /api/v1/applications/app1/start"); n != 2 {
						return fmt.Errorf("start calls = %d, want 2", n)
					}
					return nil
				}),
			},
			{
				ResourceName:      "coolify_application_git.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source", "project_uuid", "server_uuid", "environment_name", "git_repository",
					"environment_variables", "instant_deploy", "redeploy_on_update",
					"wait_for_deployment", "deployment_timeout",
				},
			},
		},
	})
}

func TestApplicationGitResourceMockPrivateGithubApp48(t *testing.T) {
	m := apptest.New(t)
	m.Coolify47 = false
	config := m.ProviderConfig() + `
resource "coolify_application_git" "test" {
  source           = "github_app"
  github_app_uuid  = "gh1"
  project_uuid     = "p1"
  server_uuid      = "s1"
  environment_uuid = "e1"

  git_repository = "acme/api"
  git_branch     = "main"
  build_pack     = "dockerfile"

  replicas                   = 3
  load_balancer_strategy     = "least_connections"
  is_sticky_session_enabled  = true
  sticky_session_cookie_name = "srv"
  ip_allowlist               = "10.0.0.0/8"
}
`
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_git.test", "replicas", "3"),
					resource.TestCheckResourceAttr("coolify_application_git.test", "load_balancer_strategy", "least_connections"),
					check(func() error {
						body := m.LastRequest("POST /api/v1/applications/private-github-app")
						if body == nil {
							return fmt.Errorf("private-github-app endpoint not called")
						}
						for k, v := range map[string]any{"github_app_uuid": "gh1", "environment_uuid": "e1", "replicas": float64(3), "ip_allowlist": "10.0.0.0/8", "is_sticky_session_enabled": true} {
							if body[k] != v {
								return fmt.Errorf("%s = %v, want %v (body %v)", k, body[k], v, body)
							}
						}
						if m.Called("POST /api/v1/applications/app1/start") {
							return fmt.Errorf("deployed without instant_deploy")
						}
						return nil
					}),
				),
			},
			{
				Config: regexp.MustCompile(`replicas += 3`).ReplaceAllString(config, "replicas = 5"),
				Check: check(func() error {
					body := m.LastRequest("PATCH /api/v1/applications/app1")
					if want := map[string]any{"replicas": float64(5)}; !reflect.DeepEqual(body, want) {
						return fmt.Errorf("update body = %v, want %v", body, want)
					}
					return nil
				}),
			},
		},
	})
}

func TestApplicationGitResourceMockDeploymentFailed(t *testing.T) {
	m := apptest.New(t)
	m.DeploymentStatus = "failed"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      gitConfig(m, "main", `{ A = "1" }`, ""),
				ExpectError: regexp.MustCompile(`(?s)ended with status "failed".*npm ERR! missing script: build`),
			},
		},
	})
}

func TestApplicationGitResourceMockValidation(t *testing.T) {
	m := apptest.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + `
resource "coolify_application_git" "test" {
  source         = "deploy_key"
  project_uuid   = "p1"
  server_uuid    = "s1"
  git_repository = "git@github.com:acme/api.git"
  git_branch     = "main"
  build_pack     = "nixpacks"
}
`,
				ExpectError: regexp.MustCompile("`private_key_uuid` is required"),
			},
			{
				Config: m.ProviderConfig() + `
resource "coolify_application_git" "test" {
  source             = "public"
  project_uuid       = "p1"
  server_uuid        = "s1"
  git_repository     = "https://github.com/acme/api"
  git_branch         = "main"
  build_pack         = "nixpacks"
  deployment_timeout = "soon"
}
`,
				ExpectError: regexp.MustCompile("positive duration"),
			},
		},
	})
}
