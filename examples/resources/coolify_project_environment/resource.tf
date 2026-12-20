resource "coolify_project" "app" {
  name = "app"
}

resource "coolify_project_environment" "staging" {
  project_uuid = coolify_project.app.id
  name         = "staging"
  description  = "Ambiente de homologação"
}
