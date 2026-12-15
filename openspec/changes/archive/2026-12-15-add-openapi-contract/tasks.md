# Tasks

## 1. Contrato

- [x] 1.1 Criar `docs/openapi.yaml` com info, cookie de sessão, schemas (`User`, `Game`, `Achievement`, `PlaytimePoint`, `Error`) e respostas de erro compartilhadas; verificar que `make lint-api` (task 2.1) passa só com isso
- [x] 1.2 Descrever `GET /health` e as rotas `/auth/steam/login`, `/auth/steam/callback`, `/auth/logout`, `/me`; verificar cada operação com resposta de sucesso e 401 onde protegida
- [x] 1.3 Descrever `/games` (filtro, ordenação), `/games/{gameId}/achievements` e `/games/{gameId}/playtime`; verificar parâmetros e valores permitidos conforme a spec

## 2. Validação e docs

- [x] 2.1 Adicionar alvo `lint-api` ao `Makefile` (`npx --yes @redocly/cli lint docs/openapi.yaml`); verificar saída 0 no contrato atual e diferente de zero com um `$ref` quebrado temporário
- [x] 2.2 Atualizar "Comandos" no `CLAUDE.md` com `make lint-api`; verificar que o comando documentado roda como escrito
