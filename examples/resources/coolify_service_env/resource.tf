# Use coolify_service_env when you need per-variable flags such as
# is_literal, is_multiline or is_shown_once. For plain KEY = "value" entries,
# prefer the `environment_variables` map on coolify_service. Do not manage the
# same key in both.

resource "coolify_service_env" "secret_key" {
  service_uuid  = coolify_service.plausible.id
  key           = "SECRET_KEY_BASE"
  value         = var.secret_key_base
  is_shown_once = true
  is_literal    = true
  comment       = "Managed by Terraform"
}
