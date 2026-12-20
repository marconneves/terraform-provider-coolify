data "coolify_service" "existing" {
  id = "service-uuid"
}

output "status" {
  value = data.coolify_service.existing.status
}

output "application_domains" {
  value = { for app in data.coolify_service.existing.applications : app.name => app.fqdn }
}
