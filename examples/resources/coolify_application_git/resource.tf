# Public repository built with Nixpacks.
resource "coolify_application_git" "web" {
  name             = "web"
  project_uuid     = "project-uuid"
  server_uuid      = "server-uuid"
  environment_name = "production"

  source         = "public"
  git_repository = "https://github.com/coollabsio/coolify-examples"
  git_branch     = "main"
  build_pack     = "nixpacks"
  base_directory = "/nodejs"

  ports_exposes = "3000"
  domains       = "https://web.example.com"

  instant_deploy      = true
  redeploy_on_update  = true
  wait_for_deployment = true
  deployment_timeout  = "20m"

  health_check_enabled = true
  health_check_path    = "/health"

  environment_variables = {
    NODE_ENV = "production"
  }
}

# Private repository through a GitHub App, built from its Dockerfile.
resource "coolify_application_git" "api" {
  name             = "api"
  project_uuid     = "project-uuid"
  server_uuid      = "server-uuid"
  environment_name = "production"

  source          = "github_app"
  github_app_uuid = "github-app-uuid"
  git_repository  = "https://github.com/acme/api"
  git_branch      = "main"
  build_pack      = "dockerfile"

  dockerfile_location = "/Dockerfile"
  ports_exposes       = "8080"

  # Coolify 4.8+ only: leave them out on Coolify 4.7.
  replicas               = 2
  load_balancer_strategy = "least_connections"
}

# Private repository through an SSH deploy key.
resource "coolify_application_git" "worker" {
  project_uuid     = "project-uuid"
  server_uuid      = "server-uuid"
  environment_name = "production"

  source           = "deploy_key"
  private_key_uuid = "private-key-uuid"
  git_repository   = "git@github.com:acme/worker.git"
  git_branch       = "main"
  build_pack       = "nixpacks"
  ports_exposes    = "3000"
}
