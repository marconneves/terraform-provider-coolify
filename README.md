# Terraform Provider Coolify

## Visão Geral
O **Terraform Provider Coolify** permite que você gerencie recursos do Coolify (servidores, aplicações, bancos de dados, etc.) como código (IaC). Este provedor integra-se à API do Coolify para automatizar o provisionamento e a configuração da sua infraestrutura.

## Tecnologias
- **Linguagem:** Go (Golang)
- **Framework:** Terraform Plugin Framework (hashicorp/terraform-plugin-framework)
- **SDK:** coolify-sdk-go (SDK customizado para a API do Coolify)
- **Gestão de Dependências:** Go Modules

## Recursos

Compatível com o Coolify **4.7** (estável) e com a documentação da API da **4.8** (release candidate). O que só existe na 4.8 está marcado *Requires Coolify 4.8+* na doc e só é enviado quando você configura.

| Grupo | Resources | Data sources |
|---|---|---|
| Aplicações | `coolify_application_dockerimage`, `coolify_application_git`, `coolify_application_dockerfile`, `coolify_application_env`, `coolify_application_storage`, `coolify_application_scheduled_task` | `coolify_application`, `coolify_application_dockerimage` |
| Bancos | `coolify_database_postgresql`, `_mysql`, `_mariadb`, `_redis`, `_mongodb`, `_keydb`, `_dragonfly`, `_clickhouse`, `_influxdb` (4.8), `coolify_database_backup` | um por engine |
| Services | `coolify_service` (one-click ou docker compose), `coolify_service_env`, `coolify_service_scheduled_task` | `coolify_service` |
| Infra | `coolify_project`, `coolify_project_environment`, `coolify_server`, `coolify_private_key`, `coolify_destination`, `coolify_s3_storage` | `coolify_project`, `coolify_project_environment`, `coolify_server`, `coolify_servers`, `coolify_private_key`, `coolify_team`, `coolify_team_members`, `coolify_version` |

Destaques:
- `wait_for_deployment` nas aplicações espera o deploy terminar e falha o apply com o status e o fim do log quando o deploy falha.
- Erros da API mostram método, rota, status e o corpo devolvido pelo Coolify.
- `max_retries` no provider controla o retry de falhas transitórias (429 em qualquer chamada; 502/503/504 e erros de rede só em leituras e deletes).
- Recursos apagados fora do Terraform saem do state no próximo plan, em vez de quebrar.

A documentação de cada recurso fica em [`docs/`](docs/) (gerada pelo tfplugindocs a partir de `templates/` e `examples/`).

## Testes

```bash
go test ./...                 # testes de unidade: cada recurso roda plan/apply/import/destroy contra um Coolify falso em memória (shared/tests/mock.go). Precisa do binário terraform.
TF_ACC=1 COOLIFY_ADDRESS=... COOLIFY_TOKEN=... go test ./...   # testes de aceitação contra uma instância real
```

Para regenerar a documentação: `make generate`. Se o tfplugindocs não conseguir executar o provider no diretório temporário, exporte o schema com `terraform providers schema -json` (com `dev_overrides`) e rode `tfplugindocs generate --providers-schema <arquivo>`.

## Como rodar localmente

### Pré-requisitos
- [Go](https://golang.org/doc/install) instalando (versão recomendada no `.go-version`)
- [Terraform](https://developer.hashicorp.com/terraform/downloads) (versão 1.0+)
- [Docker](https://docs.docker.com/get-docker/) e Docker Compose (para testes locais)

### Passo a Passo
1. **Clone o repositório:**
   ```bash
   git clone https://github.com/marconneves/terraform-provider-coolify.git
   cd terraform-provider-coolify
   ```

2. **Compile o provedor:**
   ```bash
   go build -o terraform-provider-coolify
   ```

3. **Configuração para desenvolvimento local:**
   Para testar o provedor localmente sem publicá-lo, você pode usar um arquivo `.terraformrc` no seu home directory:
   ```hcl
   provider_installation {
     dev_overrides {
       "marconneves/coolify" = "/caminho/para/o/binario/do/provedor"
     }
     direct {}
   }
   ```

4. **Rodando testes com Docker:**
   O projeto utiliza Docker Compose para subir instâncias locais do Coolify ou bancos de dados para testes de aceitação:
   ```bash
   docker compose up -d
   ```
   Execute os testes:
   ```bash
   TF_ACC=1 go test ./... -v
   ```

## Variáveis de Ambiente
As seguintes variáveis de ambiente são utilizadas para configurar o provedor:

| Variável | Descrição | Obrigatório |
|----------|-----------|-------------|
| `COOLIFY_ENDPOINT` | URL da API do Coolify (ex: `https://app.coolify.io/api/v1`) | Sim |
| `COOLIFY_API_TOKEN` | Token de autenticação da API | Sim |

## Guia de Contribuição
1. Faça um Fork do repositório.
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`).
3. Siga os padrões de código (veja [AGENTS.md](./AGENTS.md)).
4. Certifique-se de que os testes estão passando.
5. Abra um Pull Request detalhando as mudanças.

---
Desenvolvido com ❤️ pela comunidade Coolify.