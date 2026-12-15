# game-tracker

Sistema para acompanhar jogos, horas e conquistas (Steam, RetroAchievements, Xbox).

## Estrutura (alvo)
- `backend/` Go + Postgres (API REST, jobs de sync)
- `web/` React (também usado pelo desktop)
- `desktop/` Tauri embrulhando `web/`
- `mobile/` Kotlin + Jetpack Compose
- `docs/` backlog e decisões; `docs/openapi.yaml` é o contrato da API

## Regras
- Cada plataforma é um módulo que implementa a interface `Provider` (jogos, conquistas, tempo). Não espalhe lógica de plataforma fora dele.
- Web e mobile consomem a mesma API; mude `docs/openapi.yaml` antes do código.
- Tokens de terceiros (Steam key, NPSSO, OpenXBL) nunca em código ou git: variáveis de ambiente; tokens de usuários criptografados no banco.
- Sync é por polling com snapshots (as APIs não têm webhook).
- Steam exige perfil com "Detalhes do jogo" público.
- Menor solução que resolve; sem abstração antes de precisar. Teste para lógica não trivial (ex.: cálculo de % de 100%).
- Idioma: código em inglês, docs e issues em português.

## Comandos
Preencher conforme o setup (ver issue de monorepo): `make dev`, `make test`.
