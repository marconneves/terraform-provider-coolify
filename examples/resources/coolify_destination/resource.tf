resource "coolify_destination" "apps" {
  server_uuid = coolify_server.main.id
  network     = "apps-network"
  name        = "apps"
}
