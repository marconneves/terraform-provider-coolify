package database_postgresql_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common/dbmock"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

func config(m *dbmock.Mock, timeout int) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_database_postgresql" "test" {
  name                = "db"
  server_uuid         = "srv-1"
  project_uuid        = "prj-1"
  environment_name    = "production"
  public_port_timeout = %d
}
`, timeout)
}

// Covers public_port_timeout and the import added on top of the original resource.
func TestPostgresResourceMock(t *testing.T) {
	m := dbmock.New(t)
	const name = "coolify_database_postgresql.test"
	const uuid = "db-postgresql-1"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(m, 7200),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", uuid),
					resource.TestCheckResourceAttr(name, "public_port_timeout", "7200"),
					m.CheckBodyHas("POST /api/v1/databases/postgresql", 0, map[string]any{"public_port_timeout": 7200.0}, "is_public", "instant_deploy"),
				),
			},
			{
				Config: config(m, 600),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "public_port_timeout", "600"),
					m.CheckBody("PATCH /api/v1/databases/"+uuid, -1, map[string]any{"public_port_timeout": 600.0}),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"instant_deploy"},
			},
		},
	})
}

func TestDataSourceMock(t *testing.T) {
	m := dbmock.New(t)
	m.Collection("databases")["x"] = map[string]any{"uuid": "x", "name": "n", "public_port_timeout": 3600}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{{
			Config: m.ProviderConfig() + `data "coolify_database_postgresql" "t" { id = "x" }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.coolify_database_postgresql.t", "name", "n"),
				resource.TestCheckResourceAttr("data.coolify_database_postgresql.t", "public_port_timeout", "3600"),
			),
		}},
	})
}
