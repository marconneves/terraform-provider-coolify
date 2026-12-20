resource "coolify_database_mongodb" "example" {
  name             = "my-mongodb"
  description      = "Application data"
  server_uuid      = "server-uuid"
  project_uuid     = "project-uuid"
  environment_name = "production"

  image                      = "mongo:7"
  mongo_initdb_root_username = "admin"
  mongo_initdb_root_password = var.mongo_root_password
  mongo_initdb_database      = "app"

  limits_memory  = "1G"
  instant_deploy = true
}

variable "mongo_root_password" {
  type      = string
  sensitive = true
}
