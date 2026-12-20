resource "coolify_database_postgresql" "app" {
  name             = "app-db"
  server_uuid      = "server-uuid"
  project_uuid     = "project-uuid"
  environment_name = "production"
}

# Daily dump kept for 7 days locally and 30 days in S3.
resource "coolify_database_backup" "daily" {
  database_uuid = coolify_database_postgresql.app.id
  frequency     = "0 3 * * *"
  enabled       = true

  save_s3         = true
  s3_storage_uuid = "s3-storage-uuid"

  database_backup_retention_days_locally = 7
  database_backup_retention_days_s3      = 30
}
