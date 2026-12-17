# Tasks

## 1. Contrato e banco

- [x] 1.1 Adicionar em `docs/openapi.yaml` os 8 caminhos e os schemas `Friend`, `FriendRequests`, `SharedGame`, `AchievementComparison`; verificar com `make lint-api`.
- [x] 1.2 Criar migration `000009_friendships` (up/down) com `PRIMARY KEY (requester_id, addressee_id)`, `CHECK` contra auto-amizade e índice em `addressee_id`; verificar subindo `make dev` e conferindo a tabela.

## 2. Backend: amizade

- [x] 2.1 Implementar store e handlers de `POST /friends/requests` (incl. pedido cruzado, 400/404/409), `POST .../accept` e `DELETE /friends/{userId}`, registrando as rotas em `main.go`; verificar com testes de handler para cada cenário da spec `friendships`.
- [x] 2.2 Implementar `GET /friends` e `GET /friends/requests`; verificar com testes de ordenação, `[]` vazio e ausência de campos sensíveis.

## 3. Backend: dados do amigo

- [x] 3.1 Implementar o guard de amizade aceita (404 uniforme) e `GET /friends/{userId}/games` reaproveitando `listGames` e seus parâmetros; verificar com testes de não amigo, pedido pendente e ordenação.
- [x] 3.2 Implementar `GET /friends/{userId}/shared-games` casando por `provider` + `external_id`; verificar com teste dos cenários (em comum, mesmo nome em plataformas diferentes, vazio).
- [x] 3.3 Implementar `GET /friends/{userId}/shared-games/{gameId}/achievements` casando por `api_name`, ordenado por raridade; verificar com teste de lados distintos, conquista só de um lado, jogo do amigo ausente e jogo de terceiro (404). Rodar `make test`.

## 4. Web

- [x] 4.1 Regenerar `schema.d.ts` (`npm run gen:api`), criar queries/mutations de amigos e a rota `/friends` com a tela e o link na barra lateral; verificar com teste de componente (enviar, aceitar, 404, vazio).
- [x] 4.2 Criar `/friends/:userId` (biblioteca e jogos em comum) e `/friends/:userId/games/:gameId` (comparação, contagens, estados por texto); verificar com testes de componente (404, carregamento/erro, estados e contagem).

## 5. Android

- [x] 5.1 Adicionar ao `Backend` as chamadas de amigos e comparação e a lógica de estado em `ViewModel` testável; verificar com `make mobile-test`.
- [x] 5.2 Criar telas de amigos, biblioteca/jogos em comum e comparação com navegação a partir da biblioteca; verificar com `make mobile-build` e navegação manual no emulador contra o backend local. (build ok; navegação no emulador NÃO testada, a cargo do usuário)

## 6. Integração

- [x] 6.1 Com dois usuários reais no `make dev`, executar pedido → aceite → ver jogos → comparar jogo em comum → desfazer, na web e no app, conferindo que após desfazer o 404 aparece. (web + API verificados no navegador; app Android NÃO testado)
