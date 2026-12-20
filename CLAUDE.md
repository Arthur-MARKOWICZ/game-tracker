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
- `make dev`: sobe Postgres e backend (Docker Compose, build da imagem; migrations rodam no startup; `GET localhost:8080/health`). Config opcional: `cp env.example .env`.
- `make test`: `go test ./...` em `backend/`.
- `make desktop-build API_URL=https://api...`: bundle Tauri (Linux: deb/AppImage em `desktop/src-tauri/target/release/bundle/`; Windows/NSIS só gera em máquina Windows). `make desktop-dev API_URL=...` abre em dev. Backend precisa de `CORS_ORIGINS=tauri://localhost,http://tauri.localhost` e `APP_URL` HTTPS.
- `make mobile-build [API_URL=https://api...]`: APK debug em `mobile/app/build/outputs/apk/debug/` (precisa de JDK completo em `JAVA_HOME` e Android SDK). `make mobile-test`: testes unitários. No emulador, o backend local é `http://10.0.2.2:8080` e exige `APP_URL=http://10.0.2.2:8080` no `.env`; no Android 17 conceda `adb shell pm grant app.gametracker android.permission.ACCESS_LOCAL_NETWORK` após instalar o debug.
- `make lint-api`: valida `docs/openapi.yaml` (precisa de Node; usa `npx @redocly/cli@2.93.0`).
- Deploy: push em `main` com CI verde roda `.github/workflows/deploy.yml` (imagens no GHCR por SHA, `.env` gerado dos secrets do Actions, `docker-compose.prod.yml` na VPS em `/srv/game-tracker`). Produção em origem única `https://game-tracker.arthurmlopes.systems` (container `web` serve o SPA e faz proxy da API; nginx+TLS do host no repo `vps-infra`). Contrato de variáveis e bootstrap: `env.prod.example`. Rollback: `workflow_dispatch` com o SHA anterior.

## Skills e fluxo
- Fluxo: `grill-me` (esclarecer) → `openspec-propose` → implementar → `ship-changes` (testes TDD → apply → suíte completa → verify + code-review + security-review em paralelo → archive).
- UI: `design-taste`, `impeccable`, `ui-ux-pro-max`. React: `vercel-react-best-practices`, `vercel-composition-patterns`. Go: `golang-pro`. Android: `compose-performance`, `android-navigation-3`, `android-edge-to-edge`.
- Skills de terceiros foram lidas antes de copiar; não adicione nenhuma que baixe/execute binários.
