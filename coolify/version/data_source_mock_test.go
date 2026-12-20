package version_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

func TestVersionDataSourceMock(t *testing.T) {
	m := tests.NewMockCoolify(t)
	// Coolify answers GET /version with the bare version as text.
	m.Handle("GET", "/api/v1/version", func(r *tests.MockRequest) (int, any) {
		return 200, "4.0.0-beta.420.6"
	})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + `data "coolify_version" "this" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.coolify_version.this", "version", "4.0.0-beta.420.6"),
					resource.TestCheckResourceAttr("data.coolify_version.this", "id", "4.0.0-beta.420.6"),
				),
			},
		},
	})
}
