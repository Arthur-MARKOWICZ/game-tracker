# Proposal

## Why

Hoje jogos, tempo e conquistas só são sincronizados no login: quem não entra por dias vê dados velhos, e o tempo jogado ao longo do tempo se perde (cada sync sobrescreve o total). O dashboard de horas (issue 12) precisa de histórico, e a Steam não oferece webhook, então o jeito é polling com snapshots (issue 8).

## What Changes

- Job em segundo plano que, a cada intervalo configurável (`SYNC_INTERVAL`, padrão 6h), sincroniza jogos, tempo e conquistas de todos os usuários, um de cada vez.
- Cada sincronização de jogos (do job e do login) grava um snapshot de minutos jogados por jogo, em nova tabela `playtime_snapshots`.
- Migration `000005_playtime_snapshots` e variável `SYNC_INTERVAL` em `env.example`/compose.
- Sem `STEAM_API_KEY` o job não roda; `SYNC_INTERVAL=0` o desliga.

Fora do escopo: endpoint `GET /games/{gameId}/playtime` (já descrito em `docs/openapi.yaml`, implementado junto do dashboard), poda de snapshots antigos, outras plataformas.

## Capabilities

### New Capabilities
- `periodic-sync`: execução periódica, configurável e tolerante a falhas da sincronização Steam de todos os usuários.
- `playtime-snapshots`: histórico de minutos jogados por jogo, um ponto por sincronização.

### Modified Capabilities

## Impact

- `backend/cmd/server`: `config.go`, `main.go`, `store.go` (snapshot e lista de usuários), novo `job.go`; refator do `a.sync` do `main.go` para função reutilizada pelo job.
- `backend/migrations`: `000005_playtime_snapshots`.
- `env.example`, `docker-compose.yml`: `SYNC_INTERVAL`.
- Chamadas à API Steam crescem com usuários × jogos a cada ciclo (limite de 100 mil/dia por chave).
