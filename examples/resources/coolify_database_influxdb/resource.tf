# Requires Coolify 4.8+.
resource "coolify_database_influxdb" "example" {
  name             = "my-influxdb"
  server_uuid      = "server-uuid"
  project_uuid     = "project-uuid"
  environment_name = "production"

  influxdb_admin_user     = "admin"
  influxdb_admin_password = var.influxdb_password
  influxdb_admin_token    = var.influxdb_token
  influxdb_org            = "acme"
  influxdb_bucket         = "metrics"
}

variable "influxdb_password" {
  type      = string
  sensitive = true
}

variable "influxdb_token" {
  type      = string
  sensitive = true
}
