## Context

Hoje só existe `docker-compose.yml` (dev, com `build:` e portas em loopback) e `backend/Dockerfile`. O web é um SPA estático (Vite) que chama a API por URL relativa (`VITE_API_URL` vazio), então uma origem única funciona sem mudar código. A VPS (Hostinger, Ubuntu, Docker) já hospeda outros projetos atrás de um nginx do host com certbot; `Controle-horas-go` é a referência de deploy (CI → GHCR → SSH → compose). Secrets `VPS_*`, `STEAM_API_KEY`, `TOKEN_ENCRYPTION_KEY` e `POSTGRES_PASSWORD` já existem no repo.

## Goals / Non-Goals

**Goals:** push em `main` com CI verde publica a nova versão em `game-tracker.arthurmlopes.systems`; segredos só no Actions; mesma origem para web, login Steam e cookie.

**Non-Goals:** chave Steam por usuário, backup do Postgres, build de desktop/mobile no CI, rollback automático, observabilidade além da sonda de `/health`.

## Decisions

1. **Origem única via container web.** `web/Dockerfile` (build Node → `nginx:alpine`) serve `dist/` e faz proxy de `/auth /me /games /friends /health` para `backend:8080`. Espelha o proxy do Vite. Alternativa descartada: backend servir o SPA (mexe em Go, fora de escopo).
2. **Fallback de SPA igual ao do Vite.** Para as rotas proxied exceto `/auth`, se `Accept` contém `text/html` serve `index.html` (senão `/games/123` recarregado cairia na API). Implementado com `map $http_accept` no nginx. `/auth` sempre vai ao backend (navegação real do login Steam).
3. **Compose de prod com imagens, não `build:`.** `docker-compose.prod.yml`, projeto `game_tracker_prod`, `restart: unless-stopped`, `mem_limit`, logs com rotação. Só o web publica porta: `127.0.0.1:9280:80` (9080/9180/8088/3001 já ocupadas). Postgres em volume nomeado, sem porta. Backend na rede interna.
4. **Workflows.** `ci.yml` (push + PR): job backend com `services: postgres` e `TEST_DATABASE_URL`, `go vet` + `go test`; job web (`npm ci`, `npm test`, build/typecheck); job `lint-api` (`make lint-api`). `deploy.yml` dispara em `workflow_run` do CI com sucesso em `main` (e `workflow_dispatch`), como no `Controle-horas-go`: job `publish` (buildx → `ghcr.io/arthur-markowicz/game-tracker/{backend,web}:<sha>`, cache gha) e job `deploy`.
5. **Entrega do `.env` e do compose.** Job `deploy` valida os valores (obrigatórios, uma linha, `TOKEN_ENCRYPTION_KEY` = base64 de 32 bytes, `POSTGRES_PASSWORD` sem `@ / # :`), gera o `.env` com `umask 077`, envia `.env` e `docker-compose.prod.yml` por stdin (`ssh ... 'cat > file'`) para `/srv/game-tracker/` e roda `docker compose --env-file .env -f docker-compose.prod.yml up -d --wait`. O `.env` na VPS é artefato regerado a cada deploy; nunca editado à mão. `APP_URL=https://game-tracker.arthurmlopes.systems` fixo no workflow; `CORS_ORIGINS` vem de uma *variable* opcional do repo (vazia por padrão: com valor o cookie vira `SameSite=None`, e só o app desktop precisa disso).
6. **Pull no GHCR sem PAT.** O deploy faz `docker login ghcr.io` na VPS passando o `GITHUB_TOKEN` do job por stdin; o pull acontece durante o mesmo job, enquanto o token vale. Dispensa tornar as imagens públicas.
7. **SSH.** `~/.ssh/config` temporário com `VPS_HOST/USER/PORT` (padrão 22) e chave de `VPS_SSH_KEY`; `known_hosts` de `VPS_KNOWN_HOSTS` se existir, senão `ssh-keyscan` (shortcut: aceita a chave vista na primeira conexão, fixar `VPS_KNOWN_HOSTS` depois).
8. **Migrations** continuam no startup do backend (instância única); `depends_on: service_healthy` garante a ordem Postgres → backend → web.
9. **vps-infra (outro repo).** `nginx/game-tracker.conf` (proxy para `127.0.0.1:9280`, TLS certbot webroot, mesmo formato do `grafana.conf`), linha no inventário do README e alvo `/health` no job `blackbox`. O deploy do `vps-infra` só sincroniza `observabilidade/`, então o vhost é instalado uma vez à mão.

## Risks / Trade-offs

- **`POSTGRES_PASSWORD`**: o Postgres só lê na primeira inicialização do volume; trocar o secret depois quebra a conexão. Mitigação: valor definitivo desde já; documentado em `env.prod.example`.
- **`TOKEN_ENCRYPTION_KEY`**: o GitHub não devolve o valor; perder/trocar invalida tokens RA/Xbox. Mitigação: cópia no gerenciador de senhas do dono, documentado.
- **Chave Steam única**: o limite de 100 mil chamadas/dia é compartilhado; vazamento exige gerar nova chave e atualizar o secret.
- **Deploy interrompido** no meio deixa a versão anterior rodando (o `up` só troca containers recriados); rollback é re-rodar `workflow_dispatch` com o SHA anterior (shortcut: sem automação).
- **Dependência externa**: DNS de `game-tracker.arthurmlopes.systems` e certificado precisam existir antes do primeiro acesso HTTPS; o deploy em si não depende deles (o `--wait` usa o healthcheck interno).

## Migration Plan

1. Uma vez, na VPS: criar `/srv/game-tracker` com dono `VPS_USER`; DNS A do subdomínio para a VPS.
2. Instalar o vhost nginx e emitir o certificado (certbot).
3. Merge em `main` → CI → deploy; conferir `https://game-tracker.arthurmlopes.systems/health` e login Steam.
4. Rollback: `workflow_dispatch` do deploy com o SHA anterior.

## Open Questions

- DNS do subdomínio já aponta para a VPS? (precisa estar antes do certbot).
- O usuário `VPS_USER` pode rodar `docker` e escrever em `/srv`? Confirmar no bootstrap.
