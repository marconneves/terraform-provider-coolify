resource "coolify_service_scheduled_task" "backup" {
  service_uuid = coolify_service.whoami.id
  name         = "nightly-backup"
  command      = "sh /scripts/backup.sh"
  frequency    = "0 3 * * *"
  container    = "whoami"
  timeout      = 1800
}
