resource "coolify_application_scheduled_task" "scheduler" {
  application_uuid = coolify_application_git.web.id
  name             = "laravel-scheduler"
  command          = "php artisan schedule:run"
  frequency        = "* * * * *"
  timeout          = 120
}

resource "coolify_application_scheduled_task" "cleanup" {
  application_uuid = coolify_application_git.web.id
  name             = "nightly-cleanup"
  command          = "node scripts/cleanup.js"
  frequency        = "0 3 * * *"
  enabled          = false
}
