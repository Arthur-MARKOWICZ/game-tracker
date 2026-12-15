# Tasks

## 1. Módulo Go e config

- [x] 1.1 Criar `backend/go.mod` (Go 1.22) e `cmd/server/main.go` mínimo; verificar `go build ./...` em `backend/`
- [x] 1.2 Implementar leitura de config (`DATABASE_URL` obrigatória, `PORT` padrão 8080) com teste unitário cobrindo ausência da variável e porta padrão; verificar `go test ./...`

## 2. Banco, migrations e health

- [x] 2.1 Adicionar `backend/migrations` com `000001_init` (up/down) embutido via `embed` e aplicar com `golang-migrate` antes de escutar; verificar contra o Postgres do compose que a tabela `schema_migrations` existe e que uma segunda subida não altera nada
- [x] 2.2 Fazer o processo encerrar com código ≠ 0 se a migration falhar ou o banco estiver inacessível; verificar subindo com migration SQL inválida temporária (porta nunca abre)
- [x] 2.3 Implementar `GET /health` com `Ping` (timeout 2s), 200 `{"status":"ok"}` / 503; teste unitário com `Pinger` falso nos dois casos e verificação manual com `curl`

## 3. Docker e comandos

- [x] 3.1 Criar `backend/Dockerfile` multi-stage com cache de módulos; verificar `docker build` e binário estático
- [x] 3.2 Adicionar serviço `backend` ao `docker-compose.yml` (depende do Postgres saudável, healthcheck em `/health`) e atualizar `Makefile`: `dev` = `docker compose up -d --build --wait`, `test` = `go test ./...` em `backend/`; verificar `make dev` do zero e `curl localhost:8080/health` → 200, `make test` → 0
- [x] 3.3 Adicionar `DATABASE_URL`/`PORT` ao `env.example` e atualizar "Comandos" do `CLAUDE.md`; verificar que o fluxo documentado funciona como escrito e que `make dev` sem `.env` ainda sobe

## Workflow follow-up

- Rodar `ship-changes` (verify, code-review, archive) depois de aplicar.
