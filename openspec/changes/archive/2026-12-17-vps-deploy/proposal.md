# Proposal

## Why

O sistema só roda local (`make dev`). Os amigos precisam acessar de verdade, e hoje não há CI nem publicação: nada garante que `main` está verde e subir uma versão é manual. A issue 18 pede que um push em `main` publique a nova versão na VPS já usada pelos outros projetos.

## What Changes

- CI no GitHub Actions: testes do backend (com Postgres), testes do web e `lint-api`, em push e pull request.
- Imagem do web (nginx servindo o build do SPA e fazendo proxy da API), para o sistema ter uma origem única: `https://game-tracker.arthurmlopes.systems`.
- `docker-compose.prod.yml` com Postgres, backend e web a partir de imagens do GHCR; só o web publica porta, em `127.0.0.1`.
- Workflow de deploy: após o CI passar em `main`, publica as imagens com o SHA, monta o `.env` a partir dos secrets do Actions, envia por SSH e sobe a stack com `--wait`.
- Vhost nginx + TLS (certbot) e linha no inventário no repo `vps-infra`; bootstrap único da pasta na VPS.
- Fora de escopo: chave Steam por usuário (segue uma `STEAM_API_KEY` global), backup do Postgres, build de desktop/mobile no CI, rollback automático.

## Capabilities

### New Capabilities
- `production-deploy`: stack de produção em origem única, publicação por push em `main` e configuração por secrets.
- `ci-pipeline`: verificação automática (testes e lint do contrato) em push e pull request.

### Modified Capabilities

## Impact

- Novos: `.github/workflows/ci.yml`, `.github/workflows/deploy.yml`, `docker-compose.prod.yml`, `web/Dockerfile`, `web/nginx.conf`, `.dockerignore` do web, `env.prod.example` (documentação).
- Código Go e web não mudam. `docker-compose.yml` e `make dev` ficam como estão.
- Secrets no repo: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `STEAM_API_KEY`, `TOKEN_ENCRYPTION_KEY`, `POSTGRES_PASSWORD` (já criados). Opcionais: `VPS_PORT`, `VPS_KNOWN_HOSTS`.
- Outro repo: `vps-infra` (vhost, inventário, sonda de `/health`).
