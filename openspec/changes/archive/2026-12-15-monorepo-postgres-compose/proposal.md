# Proposal

## Why

O repositório só tem docs. As próximas issues (backend Go, OpenAPI, providers) precisam de um esqueleto de pastas e de um Postgres local reproduzível. Sem isso cada issue improvisa seu ambiente.

## What Changes

- Criar as pastas `backend/`, `web/`, `desktop/`, `mobile/` (`docs/` já existe), cada uma com um `.gitkeep`.
- Adicionar `docker-compose.yml` na raiz com um serviço Postgres (volume nomeado, healthcheck, credenciais via variáveis de ambiente com defaults só para dev).
- Adicionar `env.example` com as variáveis do Postgres.
- Adicionar `Makefile` com `dev` (sobe o banco) e `test` (placeholder até existir código testável).
- Atualizar a seção "Comandos" do `CLAUDE.md`.

Fora de escopo: o servidor Go, migrations, Dockerfile do backend, CI.

## Capabilities

### New Capabilities
- `local-dev-environment`: ambiente local reproduzível (banco Postgres e comandos `make`) para desenvolver o projeto.

### Modified Capabilities
<!-- nenhuma -->

## Impact

- Novos arquivos na raiz: `docker-compose.yml`, `Makefile`, `env.example`; novas pastas vazias de plataforma.
- `CLAUDE.md` (comandos) e `.gitignore` (garantir que `.env` fique fora do git).
- Dependência de desenvolvimento: Docker + Docker Compose e `make`.
