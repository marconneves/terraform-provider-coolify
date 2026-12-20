package database_clickhouse_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common/dbmock"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

const resName = "coolify_database_clickhouse.test"

func config(m *dbmock.Mock, description string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_database_clickhouse" "test" {
  name             = "db"
  description      = %q
  server_uuid      = "srv-1"
  project_uuid     = "prj-1"
  environment_name = "production"
  limits_memory    = "512M"
  clickhouse_admin_user     = "admin"
  clickhouse_admin_password = "s3cret"
  is_public                 = true
  public_port               = 9000
}

data "coolify_database_clickhouse" "test" {
  id = coolify_database_clickhouse.test.id
}
`, description)
}

func TestClickhouseResourceMock(t *testing.T) {
	m := dbmock.New(t)
	const uuid = "db-clickhouse-1"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if !m.Called("DELETE /api/v1/databases/" + uuid) {
				return fmt.Errorf("database %s was not deleted", uuid)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config(m, "d1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "id", uuid),
					resource.TestCheckResourceAttr(resName, "description", "d1"),
					resource.TestCheckResourceAttr(resName, "limits_memory", "512M"),
					resource.TestCheckResourceAttr(resName, "clickhouse_admin_user", "admin"),
					resource.TestCheckResourceAttr(resName, "clickhouse_admin_password", "s3cret"),
					resource.TestCheckResourceAttr(resName, "is_public", "true"),
					resource.TestCheckResourceAttr(resName, "public_port", "9000"),
					resource.TestCheckResourceAttr("data.coolify_database_clickhouse.test", "name", "db"),
					// Only the fields set in the configuration are sent.
					m.CheckBodyHas("POST /api/v1/databases/clickhouse", 0, map[string]any{"name": "db", "description": "d1", "server_uuid": "srv-1", "project_uuid": "prj-1", "environment_name": "production", "limits_memory": "512M", "clickhouse_admin_user": "admin", "clickhouse_admin_password": "s3cret", "is_public": true, "public_port": 9000.0}, "instant_deploy", "image"),
				),
			},
			{
				Config: config(m, "d2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "description", "d2"),
					resource.TestCheckResourceAttr("data.coolify_database_clickhouse.test", "description", "d2"),
					// Only the changed field is sent.
					m.CheckBody("PATCH /api/v1/databases/"+uuid, -1, map[string]any{"description": "d2"}),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"instant_deploy"},
			},
		},
	})
}

// A database deleted outside Terraform is recreated.
func TestClickhouseResourceMockDeletedOutside(t *testing.T) {
	m := dbmock.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(m, "d1")},
			{
				PreConfig: func() { delete(m.Collection("databases"), "db-clickhouse-1") },
				Config:    config(m, "d1"),
				Check:     resource.TestCheckResourceAttr(resName, "id", "db-clickhouse-2"),
			},
		},
	})
}
