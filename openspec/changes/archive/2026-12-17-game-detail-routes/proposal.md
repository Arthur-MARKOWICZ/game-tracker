# Proposal

## Why

O contrato (`docs/openapi.yaml`) descreve `GET /games/{gameId}/achievements` e `GET /games/{gameId}/playtime`, mas o backend só serve `/games`, `/me`, `/health` e `/stats/playtime`. A página de detalhe do web (`useAchievements`) recebe 404 e não funciona contra um backend real; o mobile também dependerá dessas rotas. Os dados já existem no banco (tabelas `achievements` e `playtime_snapshots`).

## What Changes

- `GET /games/{gameId}/achievements` (autenticado): conquistas do jogo do usuário no formato `Achievement` do contrato.
- `GET /games/{gameId}/playtime` (autenticado): histórico de horas do jogo em ordem cronológica, no formato `PlaytimePoint`.
- Ambas respondem 404 (formato de erro do contrato) quando o jogo não existe ou é de outro usuário, incluindo `gameId` que não é UUID; 401 sem sessão.
- Sem mudança em `docs/openapi.yaml` nem no web: as rotas passam a cumprir o contrato existente.

## Capabilities

### New Capabilities
- `achievements-api`: listagem das conquistas de um jogo do usuário pela API.
- `playtime-history-api`: histórico de horas (snapshots) de um jogo do usuário pela API.

### Modified Capabilities

## Impact

- Código: novo `backend/cmd/server/game_detail.go` (handlers), consultas em `store.go`, registro das rotas em `main.go`, testes Go.
- Fora de escopo: o web passar a exibir o histórico de horas por jogo (hoje só usa `/stats/playtime`); paginação.
