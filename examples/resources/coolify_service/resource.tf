# One-click service from Coolify's templates.
resource "coolify_service" "plausible" {
  type             = "plausible"
  name             = "analytics"
  project_uuid     = coolify_project.main.id
  server_uuid      = "server-uuid"
  environment_name = "production"
  instant_deploy   = true

  # Domain per compose service (the key is the service name in the compose file).
  urls = {
    plausible = "https://analytics.example.com"
  }

  environment_variables = {
    DISABLE_REGISTRATION = "invite_only"
  }

  redeploy_on_update = true
}

# Custom Docker Compose stack. Write plain YAML: the provider base64-encodes it.
resource "coolify_service" "whoami" {
  name               = "whoami"
  description        = "Echo service"
  project_uuid       = coolify_project.main.id
  server_uuid        = "server-uuid"
  environment_name   = "production"
  docker_compose_raw = file("${path.module}/docker-compose.yml")

  redeploy_on_update = true

  # Clean up everything on destroy.
  delete_volumes        = true
  delete_configurations = true
}
