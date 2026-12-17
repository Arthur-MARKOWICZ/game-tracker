# Tasks

## 1. Contrato e dados

- [x] 1.1 Atualizar `docs/openapi.yaml`: paths `PUT`/`DELETE /integrations/retroachievements`, `retroachievementsUsername` em `User`, `retroachievements` no enum de `Game.provider`; `make lint-api` passa
- [x] 1.2 Migration `000007` com `users.retroachievements_username` (up/down); backend sobe e migra sem erro (`make dev`, `/health`)
- [x] 1.3 Incluir o username em `user`, `userBySession` e `allUsers`, e funções de store para gravar/limpar o username; teste de store ou de `GET /me` com e sem conexão

## 2. Provider RA

- [x] 2.1 Cliente RA (`retroachievements.go`) com `games` paginado e `achievements` (raridade, data, ícone, % de 100%), testado com servidor `httptest` e fixtures: bate com os cenários da spec `retroachievements-sync`
- [x] 2.2 `validate` via `API_GetUserProfile` distinguindo credencial recusada de falha do RA; teste dos dois casos; a chave não aparece em erros nem logs (como `getJSON` da Steam)

## 3. Sincronização

- [x] 3.1 `syncAchievements` receber o id externo do usuário e `playedGameIDs` incluir jogos não-Steam; testes existentes da Steam continuam verdes e novo teste cobre jogo RA com 0 minutos
- [x] 3.2 `upsertGames` gravar snapshot só para `provider = 'steam'`; teste de que RA não cria snapshot e Steam continua criando
- [x] 3.3 Job periódico e conexão sincronizarem Steam e RA de forma independente por usuário; teste de que a falha de um provider não impede o outro nem apaga dados

## 4. Endpoints

- [x] 4.1 Handlers `PUT`/`DELETE /integrations/retroachievements` (400, 401, 422, 5xx, 204; sync ao conectar) registrados no `main.go`, com testes dos cenários da spec `retroachievements-connection`
- [x] 4.2 `make test` passa e, com `make dev`, a migration aplica e `PUT /integrations/retroachievements` sem sessão responde 401 (teste com conta RA real dispensado pelo usuário, sem conta no RA)

## Workflow follow-up

- Quando houver conta no RA: `RA_USERNAME=... RA_API_KEY=... go test ./cmd/server -run RALive -v` e conferir `GET /games` com os jogos RA ao lado dos da Steam.
