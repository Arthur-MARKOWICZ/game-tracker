# Design

## Context

Repositório só com docs. Esta change cria o chão para as issues seguintes (backend Go com migrations no startup via Docker, etc.).

## Goals / Non-Goals

**Goals:** pastas de plataforma, Postgres local de um comando, `make dev`/`make test`.
**Non-Goals:** servidor Go, migrations, Dockerfile do backend, CI, front/mobile scaffolding.

## Decisions

- **`.gitkeep` nas pastas vazias** em vez de READMEs: é o mínimo para o git versionar o diretório.
- **Um `docker-compose.yml` na raiz** só com `postgres` (imagem `postgres:16-alpine`). A issue do backend adiciona o serviço `backend` depois.
- **Configuração por variáveis** `POSTGRES_USER/PASSWORD/DB` e `POSTGRES_PORT` com defaults de dev no compose (`${VAR:-default}`), então `make dev` funciona sem `.env`; `env.example` documenta. `.env` já está no `.gitignore`.
- **Healthcheck** com `pg_isready -h 127.0.0.1` (TCP, não o socket do init) e `docker compose up -d --wait` no `make dev`, para só retornar com o banco pronto.
- **Volume nomeado** `pgdata` para persistência.
- **`make test`** é um alvo que não falha (`@echo`) por enquanto; cada módulo o estende quando tiver testes (shortcut: placeholder, trocar na issue do backend).
- Porta publicada só em `127.0.0.1` (senha padrão é fraca). Padrão `5432`, configurável via `POSTGRES_PORT` para evitar conflito com Postgres local.

## Risks / Trade-offs

- Senha padrão fraca só vale para dev local; o compose não deve ser usado em produção. Documentar no `env.example`.
- Exige Docker Compose v2 (`docker compose up --wait`).
