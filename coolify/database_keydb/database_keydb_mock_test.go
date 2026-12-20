package database_keydb_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common/dbmock"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

const resName = "coolify_database_keydb.test"

func config(m *dbmock.Mock, description string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_database_keydb" "test" {
  name             = "db"
  description      = %q
  server_uuid      = "srv-1"
  project_uuid     = "prj-1"
  environment_name = "production"
  limits_memory    = "512M"
  keydb_password = "s3cret"
  keydb_conf     = "maxmemory 100mb"
}

data "coolify_database_keydb" "test" {
  id = coolify_database_keydb.test.id
}
`, description)
}

func TestKeyDBResourceMock(t *testing.T) {
	m := dbmock.New(t)
	const uuid = "db-keydb-1"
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
					resource.TestCheckResourceAttr(resName, "keydb_password", "s3cret"),
					resource.TestCheckResourceAttr(resName, "keydb_conf", "maxmemory 100mb"),
					resource.TestCheckResourceAttr(resName, "status", "exited"),
					resource.TestCheckResourceAttr(resName, "public_port_timeout", "3600"),
					resource.TestCheckResourceAttr("data.coolify_database_keydb.test", "name", "db"),
					// Only the fields set in the configuration are sent.
					m.CheckBodyHas("POST /api/v1/databases/keydb", 0, map[string]any{"name": "db", "description": "d1", "server_uuid": "srv-1", "project_uuid": "prj-1", "environment_name": "production", "limits_memory": "512M", "keydb_password": "s3cret", "keydb_conf": "bWF4bWVtb3J5IDEwMG1i"}, "instant_deploy", "is_public", "image", "public_port", "public_port_timeout"),
				),
			},
			{
				Config: config(m, "d2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "description", "d2"),
					resource.TestCheckResourceAttr("data.coolify_database_keydb.test", "description", "d2"),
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
func TestKeyDBResourceMockDeletedOutside(t *testing.T) {
	m := dbmock.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(m, "d1")},
			{
				PreConfig: func() { delete(m.Collection("databases"), "db-keydb-1") },
				Config:    config(m, "d1"),
				Check:     resource.TestCheckResourceAttr(resName, "id", "db-keydb-2"),
			},
		},
	})
}
