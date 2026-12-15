# Tasks

## 1. Config e schema

- [x] 1.1 Adicionar `steamAPIKey` (opcional) e `appURL` (padrão `http://localhost:5173`) em `backend/cmd/server/config.go`; verificar com teste de `loadConfig` cobrindo padrão e valores informados.
- [x] 1.2 Criar migration `000002_users_sessions` (up/down) com `users` e `sessions` conforme o design; verificar com `make dev` subindo sem erro e `\d users`/`\d sessions` no Postgres, e o down revertendo.
- [x] 1.3 Documentar `STEAM_API_KEY` e `APP_URL` em `env.example` e repassá-las no `docker-compose.yml`; verificar que `make dev` sem `.env` continua subindo e `/health` responde 200.

## 2. Cliente Steam

- [x] 2.1 Criar `steam.go` com URL de login OpenID, validação de `return_to`, extração do SteamID do `claimed_id` e `check_authentication`; verificar com testes usando `httptest` para asserção válida, `is_valid:false`, `return_to` alheio e `claimed_id` malformado.
- [x] 2.2 Em `steam.go`, buscar `GetPlayerSummaries` e `GetOwnedGames` e derivar `gameDetailsPublic`; verificar com testes para resposta com `games`, resposta vazia (privado) e erro HTTP.

## 3. Sessão e rotas

- [x] 3.1 Criar `store.go` (`userStore` com pgx: upsert por `steam_id`, criar sessão com hash SHA-256, buscar sessão não vencida, apagar sessão) e `session.go` (token aleatório, cookie, middleware `requireSession`); verificar com testes do token/cookie (HttpOnly, SameSite=Lax, Secure conforme `APP_URL`) e do middleware com store fake (sem cookie, desconhecido, vencido, válido).
- [x] 3.2 Implementar `GET /auth/steam/login`, `GET /auth/steam/callback`, `GET /me` e `POST /auth/logout` registrados em `main.go`, com erros no formato do contrato; verificar com testes de handler cobrindo os cenários de `specs/user-auth/spec.md` (redirect, 500 sem chave, 400 forjado/cancelado, primeiro login, login repetido, 401, 204).
- [x] 3.3 Confirmar que as respostas batem com `docs/openapi.yaml` (status e schema `User`/`Error`); verificar com `make lint-api` e `make test` passando.

## 4. Web e ponta a ponta

- [x] 4.1 Em `web/vite.config.ts`, excluir `/auth` do `bypass` de `text/html`; verificar com `npm test` e `curl -H 'Accept: text/html' localhost:5173/auth/steam/login` retornando 302 da Steam, não o `index.html`.
- [x] 4.2 Verificação manual com `STEAM_API_KEY` real: entrar pelo botão da tela de login, cair na biblioteca, conferir `GET /me` com o SteamID, linha em `users`/`sessions` sem token em texto claro, aviso com perfil privado, e logout invalidando o cookie.
