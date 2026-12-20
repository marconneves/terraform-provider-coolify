package database_mongodb_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common/dbmock"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

const resName = "coolify_database_mongodb.test"

func config(m *dbmock.Mock, description string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_database_mongodb" "test" {
  name             = "db"
  description      = %q
  server_uuid      = "srv-1"
  project_uuid     = "prj-1"
  environment_name = "production"
  limits_memory    = "512M"
  mongo_conf                 = "storage.journal.enabled: true"
  mongo_initdb_root_username = "admin"
  mongo_initdb_root_password = "s3cret"
  mongo_initdb_database      = "app"
  instant_deploy             = true
}

data "coolify_database_mongodb" "test" {
  id = coolify_database_mongodb.test.id
}
`, description)
}

func TestMongoDBResourceMock(t *testing.T) {
	m := dbmock.New(t)
	const uuid = "db-mongodb-1"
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
					resource.TestCheckResourceAttr(resName, "mongo_conf", "storage.journal.enabled: true"),
					resource.TestCheckResourceAttr(resName, "mongo_initdb_root_password", "s3cret"),
					resource.TestCheckResourceAttr(resName, "mongo_initdb_database", "app"),
					resource.TestCheckResourceAttr(resName, "status", "running:healthy"),
					resource.TestCheckResourceAttr(resName, "image", "mongo:7"),
					resource.TestCheckResourceAttr("data.coolify_database_mongodb.test", "name", "db"),
					// Only the fields set in the configuration are sent.
					m.CheckBodyHas("POST /api/v1/databases/mongodb", 0, map[string]any{"name": "db", "description": "d1", "server_uuid": "srv-1", "project_uuid": "prj-1", "environment_name": "production", "limits_memory": "512M", "mongo_conf": "c3RvcmFnZS5qb3VybmFsLmVuYWJsZWQ6IHRydWU=", "mongo_initdb_root_username": "admin"}, "mongo_initdb_root_password", "mongo_initdb_database", "instant_deploy", "is_public", "image", "public_port"),
					// The password and database go in a PATCH right after the creation,
					// and the database is started only after it.
					m.CheckBody("PATCH /api/v1/databases/db-mongodb-1", 0, map[string]any{"mongo_initdb_root_password": "s3cret", "mongo_initdb_database": "app"}),
					m.CheckCalls("POST /api/v1/databases/db-mongodb-1/start", 1),
				),
			},
			{
				Config: config(m, "d2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "description", "d2"),
					resource.TestCheckResourceAttr("data.coolify_database_mongodb.test", "description", "d2"),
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
func TestMongoDBResourceMockDeletedOutside(t *testing.T) {
	m := dbmock.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(m, "d1")},
			{
				PreConfig: func() { delete(m.Collection("databases"), "db-mongodb-1") },
				Config:    config(m, "d1"),
				Check:     resource.TestCheckResourceAttr(resName, "id", "db-mongodb-2"),
			},
		},
	})
}
