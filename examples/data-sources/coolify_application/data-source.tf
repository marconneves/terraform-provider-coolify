data "coolify_application" "web" {
  id = "application-uuid"
}

output "web_url" {
  value = data.coolify_application.web.fqdn
}

output "web_source" {
  value = "${data.coolify_application.web.git_repository}@${data.coolify_application.web.git_branch} (${data.coolify_application.web.build_pack})"
}
