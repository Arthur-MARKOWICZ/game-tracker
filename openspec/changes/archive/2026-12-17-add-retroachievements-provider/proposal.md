# Proposal

## Why

O sistema só conhece a Steam. A issue 14 (Fase 2) pede o provider RetroAchievements (RA) para que jogos de retro apareçam na mesma biblioteca, com conquistas e % de 100%.

## What Changes

- Novos endpoints `PUT/DELETE /integrations/retroachievements`: o usuário informa username e API key do RA; a chave é validada contra o RA e gravada cifrada (`user_tokens`), o username fica em `users`.
- Provider RA (jogos e conquistas) no backend, atrás do mesmo contrato `provider` da Steam.
- Sincronização do RA ao conectar e no job periódico, gravando em `games`/`achievements` com `provider = retroachievements`.
- `GET /me` informa o username RA conectado (se houver); `Game.provider` passa a aceitar `retroachievements`.
- O RA não expõe tempo jogado: jogos RA têm 0 horas, `playingNow` falso e nenhum snapshot de tempo.
- Fora do escopo: tela web/desktop para informar as credenciais (usa-se a API direto), tempo jogado do RA, remoção de jogos que saíram da conta.

## Capabilities

### New Capabilities
- `retroachievements-connection`: conectar, validar, trocar e desconectar a conta RA do usuário (credenciais cifradas).
- `retroachievements-sync`: sincronização de jogos e conquistas do RA (ao conectar e periódica), com raridade e % de 100%.

### Modified Capabilities
- `games-api`: `provider` de cada jogo passa a poder ser `retroachievements`.

## Impact

- Backend Go: novo `retroachievements.go` e handlers; ajustes em `store.go` (username, snapshots, `playedGameIDs`), `achievements.go` (id externo do usuário), `main.go`, `job.go`.
- Migration `000007` (coluna `users.retroachievements_username`).
- `docs/openapi.yaml` (mudar antes do código), `web/` só pelo tipo `provider` se o lint do TS exigir.
- Depende de `TOKEN_ENCRYPTION_KEY`; sem ela a conexão responde erro explícito.
