resource "coolify_database_keydb" "example" {
  name             = "my-keydb"
  server_uuid      = "server-uuid"
  project_uuid     = "project-uuid"
  environment_name = "production"

  keydb_password = var.keydb_password
  keydb_conf     = <<-EOT
    maxmemory 256mb
    maxmemory-policy allkeys-lru
  EOT

  is_public   = true
  public_port = 6380

  limits_memory = "512M"
}

variable "keydb_password" {
  type      = string
  sensitive = true
}
