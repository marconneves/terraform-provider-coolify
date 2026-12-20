resource "coolify_server" "test" {
  name             = "example-server"
  ip               = "192.168.1.100"
  port             = "22"
  user             = "root"
  private_key_uuid = "xso0ooc4o0w4cswcwws8gswg"
  proxy_type       = "traefik"
  instant_validate = true
}
