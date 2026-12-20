# Named Docker volume.
resource "coolify_application_storage" "uploads" {
  application_uuid = coolify_application_git.web.id
  type             = "persistent"
  name             = "uploads"
  mount_path       = "/app/uploads"
}

# File mounted into the container, stored inside the application directory.
resource "coolify_application_storage" "config" {
  application_uuid = coolify_application_git.web.id
  type             = "file"
  mount_path       = "/app/config.json"
  fs_path          = "config.json"
  content = jsonencode({
    feature_flags = ["new-checkout"]
  })
}

# Host directory mounted into the container.
resource "coolify_application_storage" "shared" {
  application_uuid = coolify_application_git.web.id
  type             = "file"
  is_directory     = true
  fs_path          = "/srv/shared"
  mount_path       = "/shared"
}
