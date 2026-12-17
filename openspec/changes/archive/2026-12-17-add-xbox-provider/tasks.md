# Tasks

Testes só automatizados (httptest com fixtures; sem conta ou chave OpenXBL real).

## 1. Contrato e dados

- [x] 1.1 Atualizar `docs/openapi.yaml`: `PUT`/`DELETE /integrations/xbox`, `xboxGamertag` em `User`, `xbox` no enum de `Game.provider`; `make lint-api` passa
- [x] 1.2 Migration `000008` com `users.xbox_xuid` e `users.xbox_gamertag` (up/down); incluir em `user`, `userBySession`, `allUsers` e funções de store para gravar/limpar; teste de `GET /me` com e sem conexão

## 2. Provider Xbox

- [x] 2.1 Cliente `xbox.go` (header `X-Authorization`, base URL configurável para teste): `validate` via `/v2/account` distinguindo chave recusada, 429 e falha; teste dos casos e de que a chave não aparece em erros
- [x] 2.2 `games` e `achievements` (paginação por continuation token, raridade, data, lista vazia) com fixtures em um só arquivo; confirmar paths/campos da lista de títulos e das conquistas na doc do OpenXBL antes de fixar as fixtures, ou registrar a premissa no código com `shortcut:`
- [x] 2.3 Tratamento de 429: erro tipado que interrompe a rodada sem apagar dados; teste com servidor falso devolvendo 429 no meio

## 3. Sincronização e endpoints

- [x] 3.1 Sync Xbox ao conectar e no job, independente da Steam/RA, (a parada em 429 vale para a rodada inteira); teste de que a falha do Xbox não afeta os outros providers e de que Xbox não cria snapshot
- [x] 3.2 Handlers `PUT`/`DELETE /integrations/xbox` (400, 401, 422, 5xx, 204; troca de conta remove jogos antigos) registrados no `main.go`, com testes dos cenários da spec `xbox-connection`
- [x] 3.3 Documentar no `env.example` que `TOKEN_ENCRYPTION_KEY` agora também serve ao Xbox; `make test` e `make lint-api` passam

## Workflow follow-up

- Quando houver chave OpenXBL: validar contra a API real os paths/campos assumidos (teste `XboxLive` opcional por variável de ambiente) e conferir `GET /games` com os jogos Xbox.
