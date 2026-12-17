# Tasks

## 1. Configuração e schema

- [x] 1.1 Em `config.go`, ler `SYNC_INTERVAL` em `syncInterval` (padrão 6h, `0` desliga, inválido/negativo é erro) e documentá-la em `env.example` e `docker-compose.yml`; verificar com teste de tabela de `loadConfig` e `make test`.
- [x] 1.2 Criar migration `000005_playtime_snapshots` (up/down) conforme o design; verificar com `make dev` subindo sem erro, `\d playtime_snapshots` no Postgres e o down revertendo.

## 2. Snapshots

- [x] 2.1 Em `store.go`, fazer `upsertGames` gravar na mesma transação um snapshot por jogo recebido; verificar no Postgres do `make dev` (duas chamadas com 60 e 90 min geram 2 snapshots; lista vazia não grava; apagar o usuário remove os snapshots) e com `make test`.

## 3. Job periódico

- [x] 3.1 Em `store.go`, adicionar `allUsers(ctx)`; extrair o sync de usuário do `main.go` para uma função reutilizada pelo login (conquistas em goroutine) e pelo job (conquistas síncronas); verificar com `make test` e login existente sem regressão.
- [x] 3.2 Criar `job.go` com o laço (primeiro ciclo ao subir, espera `SYNC_INTERVAL` após cada ciclo, usuários em sequência, erro por usuário só em log, para com o contexto) e iniciá-lo no `main.go` quando houver `STEAM_API_KEY` e intervalo > 0, com `shortcut:` sobre HTTP 429; verificar com testes e fakes: 2 usuários com falha no primeiro, contexto cancelado interrompe, perfil privado não gera snapshot.
- [x] 3.3 Verificação manual: subir com `SYNC_INTERVAL=1m` e `STEAM_API_KEY` real, conferir após 2 ciclos 2 snapshots por jogo em `playtime_snapshots`; rodar `make test` e `make lint-api`. Sem chave real, registrar o que não foi executado. **(ciclo com chave Steam real não executado; migration, snapshots, cascade e down verificados em Postgres descartável; make test passa)**
