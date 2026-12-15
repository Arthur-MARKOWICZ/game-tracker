# Tasks

## 1. Estrutura

- [x] 1.1 Criar `backend/`, `web/`, `desktop/`, `mobile/` com `.gitkeep` em cada

## 2. Postgres local

- [x] 2.1 Criar `docker-compose.yml` com serviço `postgres` (imagem 16-alpine, volume `pgdata`, healthcheck `pg_isready`, variáveis com defaults de dev)
- [x] 2.2 Criar `env.example` com `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT` e aviso de uso só em dev
- [x] 2.3 Confirmar que `.env` continua no `.gitignore`

## 3. Makefile e docs

- [x] 3.1 Criar `Makefile` com `dev` (`docker compose up -d --wait`) e `test` (placeholder que sai com 0)
- [x] 3.2 Preencher a seção "Comandos" do `CLAUDE.md` com `make dev` e `make test`

## 4. Verificação

- [x] 4.1 `make dev` sobe o banco e `docker compose exec postgres pg_isready` responde OK
- [x] 4.2 Parar e subir de novo mantém os dados (volume)
- [x] 4.3 `make test` sai com código 0
