# Proposal

## Why

A biblioteca Steam já está no banco (issue 6), mas sem conquistas: não há % de 100% por jogo nem lista de conquistas, que são o centro do produto e dependência das telas de lista e detalhe (issues 10 e 11) e do `GET /games`. Esta change é a issue 7.

## What Changes

- Buscar na Steam, por jogo, o esquema de conquistas (nome, descrição, ícone, oculta), as conquistas do usuário (desbloqueada, data) e a raridade global.
- Gravar as conquistas em nova tabela `achievements` e, em `games`, as contagens desbloqueadas/total e o percentual de conclusão (nulo para jogo sem conquistas; 100 = jogo completo).
- Calcular o percentual numa função pura, com teste unitário.
- Rodar a sincronização de conquistas em segundo plano depois do login, sem atrasar nem impedir a sessão.
- Acrescentar `hidden` e `rarityPercent` ao schema `Achievement` em `docs/openapi.yaml` (contrato muda antes do código).

## Capabilities

### New Capabilities
- `steam-achievements-sync`: conquistas, raridade global e percentual de conclusão de cada jogo Steam do usuário gravados no banco.

### Modified Capabilities
- `api-contract`: o schema de conquista passa a informar raridade global e se a conquista é oculta.

## Impact

- `backend/cmd/server`: `steam.go` (3 endpoints da Steam, `provider` ganha `achievements`), `store.go`, `main.go`/`auth.go` (gatilho em segundo plano), testes.
- `backend/migrations`: `000004_achievements` (tabela nova e colunas em `games`).
- `docs/openapi.yaml`: dois campos novos em `Achievement`.
- Fora do escopo: endpoints `GET /games` e `GET /games/{id}/achievements` (a leitura pela API fica para outra issue), snapshots de horas, job periódico (issue 8), remoção de conquistas antigas.
- Premissa: "pronto quando" é verificado no banco, já que o backend ainda não serve esses endpoints.
