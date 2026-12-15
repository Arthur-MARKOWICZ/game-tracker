# Proposal

## Why

O monorepo e o Postgres local já existem (issue 01), mas não há servidor. As próximas issues (OpenAPI, Provider, login Steam) precisam de um backend Go que suba, conecte no banco e tenha o esquema sempre atualizado, tanto no host quanto em Docker.

## What Changes

- Criar o módulo Go em `backend/` com servidor HTTP (`net/http`), config por variáveis de ambiente e pool `pgx`.
- Aplicar as migrations pendentes (`golang-migrate`, arquivos `.sql` embutidos via `embed`) no startup, antes de aceitar requisições; falha na migration encerra o processo com erro.
- Adicionar `GET /health`: faz `Ping` no Postgres com timeout curto; responde 200 `{"status":"ok"}` ou 503.
- Adicionar `backend/Dockerfile` e o serviço `backend` no `docker-compose.yml` (depende do Postgres saudável; healthcheck no `/health`).
- **MODIFICADO**: `make dev` passa a subir Postgres **e** backend (com build da imagem). `make test` passa a rodar `go test ./...` em `backend/`.
- Adicionar `DATABASE_URL`/`PORT` ao `env.example` e atualizar "Comandos" do `CLAUDE.md`.
- Uma migration inicial mínima (sem tabelas de negócio) para provar o fluxo.

Fora de escopo: tabelas de negócio, login, OpenAPI, CI, pipeline de deploy (o mecanismo "em todo deploy" é o próprio startup do container).

## Capabilities

### New Capabilities
- `backend-runtime`: servidor Go configurado por env, com migrations automáticas no startup e endpoint de saúde.

### Modified Capabilities
- `local-dev-environment`: `make dev` passa a subir também o backend; `make test` passa a executar os testes do backend.

## Impact

- Novos: `backend/` (código Go, `migrations/`, `Dockerfile`).
- Alterados: `docker-compose.yml`, `Makefile`, `env.example`, `CLAUDE.md`.
- Dependências Go: `pgx`, `golang-migrate`. Go 1.22 (versão local); imagem de build com a mesma versão.
