resource "coolify_private_key" "deploy" {
  name        = "deploy-key"
  description = "Chave SSH dos servidores de produção"
  private_key = file("~/.ssh/coolify_ed25519")
}

output "deploy_public_key" {
  value = coolify_private_key.deploy.public_key
}
