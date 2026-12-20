resource "coolify_database_dragonfly" "example" {
  name             = "my-dragonfly"
  server_uuid      = "server-uuid"
  project_uuid     = "project-uuid"
  environment_name = "production"

  dragonfly_password = var.dragonfly_password

  limits_memory = "1G"
  limits_cpus   = "1"
}

variable "dragonfly_password" {
  type      = string
  sensitive = true
}
