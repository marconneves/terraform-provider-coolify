package application_datasource_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_common/apptest"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

func TestApplicationDataSourceMock(t *testing.T) {
	m := apptest.New(t)
	m.AddApp("abc", map[string]any{
		"name": "web", "fqdn": "https://web.example.com", "status": "running:healthy",
		"git_repository": "acme/web", "git_branch": "main", "build_pack": "nixpacks", "ports_exposes": "3000",
	})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + `data "coolify_application" "web" { id = "abc" }`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.coolify_application.web", "name", "web"),
					resource.TestCheckResourceAttr("data.coolify_application.web", "fqdn", "https://web.example.com"),
					resource.TestCheckResourceAttr("data.coolify_application.web", "status", "running:healthy"),
					resource.TestCheckResourceAttr("data.coolify_application.web", "git_repository", "acme/web"),
					resource.TestCheckResourceAttr("data.coolify_application.web", "git_commit_sha", "HEAD"),
					resource.TestCheckResourceAttr("data.coolify_application.web", "build_pack", "nixpacks"),
					resource.TestCheckResourceAttr("data.coolify_application.web", "environment_id", "7"),
					resource.TestCheckNoResourceAttr("data.coolify_application.web", "docker_registry_image_name"),
					resource.TestCheckNoResourceAttr("data.coolify_application.web", "replicas"),
				),
			},
			{
				Config:      m.ProviderConfig() + `data "coolify_application" "missing" { id = "nope" }`,
				ExpectError: regexp.MustCompile(`No application with UUID "nope"`),
			},
		},
	})
}
