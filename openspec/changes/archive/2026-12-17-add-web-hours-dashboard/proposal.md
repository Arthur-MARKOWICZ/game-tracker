# Proposal

## Why

A issue 12 pede um dashboard com horas por semana e jogos mais jogados, refletindo os snapshots do banco. Os snapshots já são gravados (issues 6 e 8), mas nenhum endpoint os expõe e o web não tem tela que os mostre.

## What Changes

- Novo endpoint `GET /stats/playtime` (contrato em `docs/openapi.yaml` primeiro) que devolve horas por semana (últimas 12 semanas) e os jogos mais jogados, calculados dos snapshots.
- Backend Go: consulta de snapshots por usuário e função pura que converte totais acumulados em horas por semana.
- Web: nova página `/dashboard` com gráfico de barras semanal (SVG, sem biblioteca de gráficos) e lista dos jogos mais jogados, com estados de carregamento, vazio e erro.
- Biblioteca ganha um link para o dashboard.
- Fora de escopo: filtro de período, gráfico por jogo (`/games/{id}/playtime` continua só no contrato), endpoints `/games` e de conquistas no backend (ainda não implementados; o dashboard não depende deles).

## Capabilities

### New Capabilities
- `playtime-stats`: cálculo e entrega de horas por semana e jogos mais jogados a partir dos snapshots.
- `web-hours-dashboard`: tela do web com o gráfico semanal e o ranking de jogos.

### Modified Capabilities
- `api-contract`: o contrato passa a cobrir `GET /stats/playtime`.
- `web-games-library`: a biblioteca passa a ter navegação para o dashboard.

## Impact

- `docs/openapi.yaml`, `web/src/api/schema.d.ts` (gerado por `npm run gen:api`).
- `backend/cmd/server/`: novo handler, consulta em `store.go`, rota em `main.go`.
- `web/src/`: `pages/DashboardPage.tsx`, `lib/` para formatar semanas, `api/queries.ts`, `App.tsx`, `LibraryPage.tsx`, `styles.css`.
- Sem dependências novas nem migrations (usa `playtime_snapshots` existente).
