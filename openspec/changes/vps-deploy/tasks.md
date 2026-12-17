## 1. Imagem do web (origem única)

- [x] 1.1 `web/nginx.conf`: serve `dist/`, proxy de `/auth /me /games /friends /health` para `backend:8080` com `X-Forwarded-Proto`, fallback de SPA por `Accept: text/html` (exceto `/auth`), cache longo em `/assets`, `index.html` sem cache
- [x] 1.2 `web/Dockerfile` (Node build → `nginx:alpine` pinado) e `web/.dockerignore` (`node_modules`, `dist`)
- [x] 1.3 Testar localmente: buildar a imagem, subir com o backend e checar `/games/123` (HTML), `GET /games` JSON (API) e `/auth/steam/login` (backend)

## 2. Compose de produção

- [x] 2.1 `docker-compose.prod.yml` (`name: game_tracker_prod`): postgres (volume, healthcheck, sem porta), backend por imagem (`DATABASE_URL`, `STEAM_API_KEY`, `APP_URL`, `CORS_ORIGINS`, `SYNC_INTERVAL`, `TOKEN_ENCRYPTION_KEY`), web em `127.0.0.1:9280:80`; `restart`, `mem_limit`, logging com rotação, variáveis obrigatórias com `:?`
- [x] 2.2 `env.prod.example` documentando variáveis, os avisos de `POSTGRES_PASSWORD` e `TOKEN_ENCRYPTION_KEY` e o bootstrap da VPS
- [x] 2.3 `docker compose -f docker-compose.prod.yml config -q` com valores de teste

## 3. CI

- [x] 3.1 `.github/workflows/ci.yml`: job backend (Postgres de serviço, `TEST_DATABASE_URL`, `go vet`, `go test`), job web (`npm ci`, `npm test`, `npm run build`), job `lint-api`
- [ ] 3.2 Rodar o CI num branch/PR e confirmar verde; confirmar que uma falha de teste derruba o job

## 4. Deploy

- [x] 4.1 `.github/workflows/deploy.yml`: gatilho `workflow_run` (CI ok em `main`) + `workflow_dispatch` com SHA; job `publish` (buildx, GHCR, tags por SHA, cache gha)
- [x] 4.2 Job `deploy`: SSH (`VPS_*`, `VPS_PORT` padrão 22, `known_hosts`), validação dos valores (obrigatórios, uma linha, chave de 32 bytes, senha sem `@ / # :`), `.env` com `umask 077` enviado por stdin, `docker login ghcr.io` na VPS com `GITHUB_TOKEN`, `compose up -d --wait`, limpeza de imagens antigas
- [x] 4.3 Garantir que nenhum secret aparece em log ou argumento de comando

## 5. Infra na VPS e vps-infra (outro repo)

- [ ] 5.1 Bootstrap (você, na VPS): `/srv/game-tracker` com dono `VPS_USER`, DNS A de `game-tracker.arthurmlopes.systems`, usuário no grupo `docker`
- [ ] 5.2 `vps-infra`: `nginx/game-tracker.conf` (proxy `127.0.0.1:9280`, TLS certbot), linha no inventário do README, alvo `/health` no job `blackbox`; instalar o vhost e emitir o certificado
- [x] 5.3 Atualizar `CLAUDE.md`/README do game-tracker com os comandos e o fluxo de deploy

## 6. Primeiro deploy

- [ ] 6.1 Merge em `main`, acompanhar CI e deploy, conferir `https://game-tracker.arthurmlopes.systems/health`
- [ ] 6.2 Login Steam ponta a ponta, sync de um perfil público e persistência após `compose restart`
