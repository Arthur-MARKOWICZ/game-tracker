# Proposal

## Why

A issue 16 (Fase 3) pede o provider Xbox via OpenXBL para que jogos e conquistas do Xbox apareçam na mesma biblioteca da Steam e do RetroAchievements.

## What Changes

- Novos endpoints `PUT/DELETE /integrations/xbox`: o usuário informa a própria API key do OpenXBL; ela é validada (`GET /v2/account`, que devolve o XUID) e gravada cifrada em `user_tokens`; o XUID fica em `users`.
- Provider Xbox (jogos e conquistas) atrás do contrato `provider`, sincronizado ao conectar e no job periódico, gravando em `games`/`achievements` com `provider = xbox`.
- `GET /me` informa `xboxGamertag` quando conectado; `Game.provider` passa a aceitar `xbox`.
- Cada usuário usa a própria chave do OpenXBL (plano grátis: 150 req/h por chave, 429 acima disso); nenhuma chave do projeto.
- Premissa: o tempo jogado do Xbox não é sincronizado nesta change (0 horas, sem snapshot), como no RA.
- Fora do escopo: fluxo OAuth/Azure do OpenXBL, tela de credenciais no web/desktop/mobile, tempo jogado, remoção de jogos que saíram da conta, amigos.

## Capabilities

### New Capabilities
- `xbox-connection`: conectar, validar, trocar e desconectar a conta Xbox (API key OpenXBL cifrada).
- `xbox-sync`: sincronização de jogos e conquistas do Xbox (ao conectar e periódica), com raridade e % de 100%.

### Modified Capabilities
- `games-api`: `provider` pode ser `xbox`.

## Impact

- Backend Go: novo `xbox.go` e handlers; ajustes em `store.go` (xuid/gamertag), `main.go`, `job.go`.
- Migration `000008` (colunas `users.xbox_xuid`, `users.xbox_gamertag`).
- `docs/openapi.yaml` muda antes do código; `web/` só pelo tipo `provider` se o TS exigir.
- Depende de `TOKEN_ENCRYPTION_KEY`.
- Risco: a doc da API do OpenXBL é renderizada por JS e não pôde ser lida; paths/campos de títulos e conquistas são assumidos e ficam cobertos só por fixtures (ver design).
