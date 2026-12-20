resource "coolify_application_dockerfile" "maintenance" {
  name             = "maintenance-page"
  project_uuid     = "project-uuid"
  server_uuid      = "server-uuid"
  environment_name = "production"

  dockerfile = <<-DOCKERFILE
    FROM nginx:alpine
    RUN echo '<h1>Back soon</h1>' > /usr/share/nginx/html/index.html
    EXPOSE 80
  DOCKERFILE

  ports_exposes = "80"
  domains       = "https://maintenance.example.com"

  instant_deploy      = true
  redeploy_on_update  = true
  wait_for_deployment = true

  limits_memory = "128M"
}
