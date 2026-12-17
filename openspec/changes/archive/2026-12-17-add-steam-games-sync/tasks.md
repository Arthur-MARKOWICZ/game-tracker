# Tasks

## 1. Schema

- [x] 1.1 Criar migration `000003_games` (up/down) com a tabela `games` e a restrição única conforme o design; verificar com `make dev` subindo sem erro, `\d games` no Postgres e o down revertendo.

## 2. Provider Steam

- [x] 2.1 Definir `game` e `provider` (mínima) e implementar `games()` em `steam.go` com `GetOwnedGames` (`include_appinfo=1`) e `GetRecentlyPlayedGames`, URL de imagem derivada do appid; verificar com testes `httptest`: biblioteca com 3 jogos, recentes mesclados, jogo com 0 minutos, resposta sem `games` (lista vazia, sem erro) e erro HTTP.

## 3. Persistência e gatilho

- [x] 3.1 Em `store.go`, adicionar `upsertGames(ctx, userID, provider, []game)` com batch em transação e `updated_at`; verificar na etapa 3.3 com Postgres real (sem duplicar em segunda execução e atualizando minutos).
- [x] 3.2 Criar `sync(ctx, user)` (provider + store) e chamá-lo no callback de `auth.go` após `createSession`, com timeout de 15 s e erro apenas em log; verificar com testes de handler e `gameStore` fake: login grava jogos, falha da Steam não impede sessão/redirect.
- [x] 3.3 Verificação manual com `STEAM_API_KEY` real: logar, conferir linhas em `games` (nome, minutos, recentes), logar de novo sem duplicar, e com perfil privado nenhuma linha e login normal; rodar `make test` e `make lint-api`. **(login real com chave Steam não executado: aceito pelo usuário; SQL e testes cobertos em Postgres local)**
