data "coolify_servers" "all" {}

output "reachable_servers" {
  value = [for s in data.coolify_servers.all.servers : s.name if s.is_reachable]
}
