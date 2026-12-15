# Proposal

## Why

O contrato já descreve `/auth/steam/login`, `/auth/steam/callback`, `/auth/logout` e `/me`, e o web já tem a tela de login e o aviso de perfil privado, mas o backend não implementa nada disso: não há tabela de usuários nem sessão. Sem login, nenhum amigo consegue entrar e os dados de jogos não têm dono. É a issue 5 "Login com Steam (OpenID) e cadastro de usuários".

## What Changes

- Login via Steam OpenID: `GET /auth/steam/login` redireciona para a Steam; `GET /auth/steam/callback` valida a asserção, cria ou atualiza o usuário e abre a sessão.
- Sessão por cookie `session` (HttpOnly, SameSite=Lax) apoiada em tabela no Postgres.
- `GET /me` devolve o perfil, incluindo `gameDetailsPublic`; `POST /auth/logout` encerra a sessão.
- Migration com as tabelas `users` e `sessions`.
- Nova configuração por variáveis de ambiente: `STEAM_API_KEY` e `APP_URL`.
- Ajuste do proxy de dev do web para que a navegação do login chegue ao backend.

## Capabilities

### New Capabilities
- `user-auth`: login com Steam, cadastro do usuário no primeiro login, sessão por cookie, perfil do usuário autenticado e logout.

### Modified Capabilities
Nenhuma. O contrato da API (`docs/openapi.yaml`) já cobre os endpoints e não muda.

## Impact

- Código: `backend/cmd/server` (rotas, middleware de sessão, cliente Steam), `backend/migrations` (nova migration), `web/vite.config.ts` (proxy).
- Config: `env.example`, `docker-compose.yml` (repassa `STEAM_API_KEY` e `APP_URL`).
- Dependências: nenhuma nova (`net/http`, `crypto/rand` e pgx já presentes).
- Fora de escopo: sincronização de jogos/conquistas, tokens de usuário para Xbox/RetroAchievements, limpeza periódica de sessões expiradas, banner do web (já existe).
