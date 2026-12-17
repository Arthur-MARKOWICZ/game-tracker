# Tasks

## 1. Contrato e schema

- [x] 1.1 Em `docs/openapi.yaml`, acrescentar `hidden` (boolean) e `rarityPercent` (0 a 100) ao schema `Achievement`; verificar com `make lint-api` terminando com código 0.
- [x] 1.2 Criar migration `000004_achievements` (up/down) conforme o design; verificar com `make dev` subindo sem erro, `\d achievements` e `\d games` no Postgres e o down revertendo.

## 2. Provider Steam

- [x] 2.1 Criar `completion(unlocked, total int) *float64` com teste de tabela (0 de N, parcial, 100, total 0 → nulo); verificar com `make test`.
- [x] 2.2 Implementar `achievements()` em `steam.go` (esquema, depois conquistas do usuário e raridade global; jogo sem conquistas devolve lista vazia sem chamar as outras duas) e acrescentá-lo à interface `provider`; verificar com testes `httptest`: jogo com conquistas, conquista oculta, jogo sem conquistas, ícone colorido/cinza e erro HTTP.

## 3. Persistência e gatilho

- [x] 3.1 Em `store.go`, adicionar `upsertAchievements(ctx, userID, provider, externalGameID, []achievement)` que grava as linhas e atualiza contagens e `completion_percent` do jogo numa transação; verificar na etapa 3.3 com Postgres real (sem duplicar e atualizando desbloqueio).
- [x] 3.2 Criar `syncAchievements` (jogos com `playtime_minutes > 0`, concorrência 5, erro por jogo em log) e dispará-lo em goroutine com timeout de 5 min após o sync de jogos no callback; verificar com testes de handler e fakes: redirect não espera, falha de um jogo não impede os outros, perfil privado não faz chamadas.
- [x] 3.3 Verificação manual com `STEAM_API_KEY` real: logar, conferir em `achievements` e `games` (contagens, % e raridade), logar de novo sem duplicar; rodar `make test` e `make lint-api`. **(login real com chave Steam não executado; migration, up/down e SQL de upsert verificados em Postgres local; make test e make lint-api passam)**
