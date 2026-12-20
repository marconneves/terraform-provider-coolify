resource "coolify_database_clickhouse" "example" {
  name             = "my-clickhouse"
  server_uuid      = "server-uuid"
  project_uuid     = "project-uuid"
  environment_name = "production"

  clickhouse_admin_user     = "admin"
  clickhouse_admin_password = var.clickhouse_password

  limits_memory = "2G"
}

variable "clickhouse_password" {
  type      = string
  sensitive = true
}
