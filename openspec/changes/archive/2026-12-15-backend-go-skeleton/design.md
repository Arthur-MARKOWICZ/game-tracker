# Design

## Context

Já existem `docker-compose.yml` (só Postgres, com healthcheck), `Makefile` (`dev`, `test` placeholder) e `env.example`. `backend/` só tem `.gitkeep`. Go local: 1.22.2. Ver proposal.md para a motivação.

## Goals / Non-Goals

**Goals:**
- Um binário que migra e serve, idêntico no host e no container.
- Estrutura mínima: o que as próximas issues precisam para plugar rotas e providers.

**Non-Goals:**
- Camadas (repository/service), router externo, logging estruturado, graceful shutdown elaborado.
- Tabelas de negócio.

## Decisions

- **Layout**: `backend/go.mod`, `backend/cmd/server/main.go` (config, migrate, pool, servidor), `backend/migrations/*.sql` com `embed` num pacote `migrations`. Sem pacotes extras até haver necessidade; `/health` e a leitura de config ficam pequenos e testáveis (função que recebe um `Pinger`/`getenv`).
- **HTTP**: `net/http` com padrão `GET /health` (Go 1.22). Alternativa chi/gin: descartada, sem necessidade ainda.
- **Banco**: `pgx/v5` (`pgxpool`). `/health` usa `Ping` com `context.WithTimeout` de 2s.
- **Migrations**: `golang-migrate` como biblioteca, fonte `iofs` sobre o `embed.FS` e driver `pgx/v5`, executadas em `main` antes de `ListenAndServe`. `ErrNoChange` não é erro. Qualquer outro erro → `log.Fatal` (saída ≠ 0). O lock por advisory lock do próprio migrate serializa réplicas concorrentes. Alternativa goose: descartada (migrations em Go não são necessárias).
- **"Todo deploy"**: não há pipeline ainda; como a migration roda no startup do container, todo deploy do backend a executa. Quando houver CI/CD, nada muda no código.
- **Docker**: build multi-stage (`golang:1.22-alpine` → imagem final mínima, binário estático `CGO_ENABLED=0`). Compose: serviço `backend` com `depends_on: postgres: condition: service_healthy`, `DATABASE_URL` apontando para o host `postgres`, healthcheck chamando `/health` com `wget` (já vem no busybox da imagem alpine final).
- **Dev**: `make dev` = `docker compose up -d --build --wait` (ambos). Rodar o backend no host continua possível com `DATABASE_URL` apontando para `localhost`; o `env.example` documenta.
- **Migration inicial**: `000001_init.up.sql`/`.down.sql` contendo apenas um comentário SQL, só para provar o fluxo (a tabela `schema_migrations` do golang-migrate é criada sozinha); as tabelas reais vêm com as issues de login/Steam.

## Risks / Trade-offs

- [Rebuild de imagem a cada mudança no `make dev`] → cache de módulos Go no Dockerfile (copiar `go.mod`/`go.sum` antes do código).
- [Várias réplicas migrando juntas] → advisory lock do golang-migrate; migrations devem ser compatíveis com a versão anterior do código durante o deploy.
- [Migration que falha derruba o container em loop] → intencional (a issue exige que a falha impeça a subida); o log traz o erro.
- [Imagem final com `wget` só para healthcheck] → aceitável em alpine; troca por binário próprio se a imagem virar `scratch`.
- [Migration falha e deixa `schema_migrations` dirty] → o container reinicia em loop com `Dirty database version` até o reparo manual (corrigir o SQL e `UPDATE schema_migrations SET dirty=false, version=<anterior>`). Escrever migrations pequenas e idempotentes.
- [Senha do Postgres com caracteres reservados de URL (`@ / # :`) quebra a `DATABASE_URL` do compose] → usar senhas sem esses caracteres no `.env` (nota no `env.example`).
