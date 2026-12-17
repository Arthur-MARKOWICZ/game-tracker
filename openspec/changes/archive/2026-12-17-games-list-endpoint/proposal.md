# Proposal

## Why

`docs/openapi.yaml` define `GET /games` e o web (`useGames`) o chama, mas o backend não registra a rota: responde 404. Sem ela a biblioteca, a prateleira e o app desktop (change `desktop-tauri-shell`, critério "lista os jogos") não funcionam contra um backend real. Os dados já são gravados pelos syncs (`games` com horas e conquistas).

## What Changes

- Novo endpoint `GET /games` (autenticado) que devolve os jogos do usuário no formato `Game` do contrato, com `hoursPlayed`, `playingNow`, `achievementsUnlocked`, `achievementsTotal` e `completionPercent`.
- Suporte aos parâmetros do contrato `filter` (`completed`, `playing`), `sort` (`name`, `hours`, `completion`) e `order` (`asc`, `desc`); valor inválido responde 400.
- Sem mudança em `docs/openapi.yaml` nem no web: o endpoint passa a cumprir o contrato existente.

## Capabilities

### New Capabilities
- `games-api`: listagem dos jogos do usuário autenticado pela API, com filtro e ordenação.

### Modified Capabilities

## Impact

- Código: novo `backend/cmd/server/games.go` (handler + consulta em `store.go`), registro da rota em `main.go`, testes Go.
- Fora de escopo: `GET /games/{gameId}/achievements` e `GET /games/{gameId}/playtime`, também ausentes do backend (ficam para outra change); mudar o web para usar os parâmetros do servidor.
