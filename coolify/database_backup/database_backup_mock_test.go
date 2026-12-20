package database_backup_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common/dbmock"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

const resName = "coolify_database_backup.test"

func newMock(t *testing.T) *dbmock.Mock {
	m := dbmock.New(t)
	m.Collection("databases")["db-1"] = map[string]any{"uuid": "db-1", "name": "pg", "status": "running:healthy"}
	return m
}

func config(m *dbmock.Mock, body string) string {
	return m.ProviderConfig() + `
resource "coolify_database_backup" "test" {
  database_uuid = "db-1"
` + body + `
}
`
}

func TestDatabaseBackupResourceMock(t *testing.T) {
	m := newMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if !m.Called("DELETE /api/v1/databases/db-1/backups/bk-1") {
				return fmt.Errorf("backup was not deleted")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config(m, `
  frequency                                     = "daily"
  database_backup_retention_amount_locally      = 5
  database_backup_retention_max_storage_locally = 2.5
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "id", "bk-1"),
					resource.TestCheckResourceAttr(resName, "frequency", "daily"),
					resource.TestCheckResourceAttr(resName, "enabled", "true"),
					resource.TestCheckResourceAttr(resName, "save_s3", "false"),
					resource.TestCheckResourceAttr(resName, "database_backup_retention_amount_locally", "5"),
					resource.TestCheckResourceAttr(resName, "database_backup_retention_max_storage_locally", "2.5"),
					resource.TestCheckResourceAttr(resName, "database_backup_retention_max_storage_s3", "0"),
					resource.TestCheckResourceAttr(resName, "timeout", "3600"),
					resource.TestCheckNoResourceAttr(resName, "s3_storage_uuid"),
					// Only the fields set in the configuration are sent.
					m.CheckBody("POST /api/v1/databases/db-1/backups", 0, map[string]any{
						"frequency": "daily",
						"database_backup_retention_amount_locally":      5.0,
						"database_backup_retention_max_storage_locally": 2.5,
					}),
				),
			},
			{
				Config: config(m, `
  frequency                                     = "0 3 * * *"
  enabled                                       = false
  database_backup_retention_amount_locally      = 5
  database_backup_retention_max_storage_locally = 2.5
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "frequency", "0 3 * * *"),
					resource.TestCheckResourceAttr(resName, "enabled", "false"),
					// Only the changed fields are sent.
					m.CheckBody("PATCH /api/v1/databases/db-1/backups/bk-1", -1, map[string]any{
						"frequency": "0 3 * * *",
						"enabled":   false,
					}),
				),
			},
			{
				Config: config(m, `
  frequency                                     = "0 3 * * *"
  enabled                                       = false
  save_s3                                       = true
  s3_storage_uuid                               = "s3-1"
  database_backup_retention_amount_locally      = 5
  database_backup_retention_max_storage_locally = 2.5
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "s3_storage_uuid", "s3-1"),
					m.CheckBody("PATCH /api/v1/databases/db-1/backups/bk-1", -1, map[string]any{
						"save_s3":         true,
						"s3_storage_uuid": "s3-1",
					}),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateId:     "db-1/bk-1",
				ImportStateVerify: true,
			},
			{
				ResourceName:  resName,
				ImportState:   true,
				ImportStateId: "bk-1",
				ExpectError:   regexp.MustCompile(`Invalid import ID`),
			},
		},
	})
}

// A backup deleted outside Terraform is recreated.
func TestDatabaseBackupResourceMockDeletedOutside(t *testing.T) {
	m := newMock(t)
	cfg := config(m, `  frequency = "daily"`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: cfg},
			{
				PreConfig: func() { delete(m.Collection("backups"), "bk-1") },
				Config:    cfg,
				Check:     resource.TestCheckResourceAttr(resName, "id", "bk-2"),
			},
		},
	})
}
