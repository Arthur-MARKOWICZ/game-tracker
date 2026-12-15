# Design

## Context

O backend é um único pacote `main` em `backend/cmd/server` (config, `/health`, migrations no startup, pgx). A migration atual é vazia. O contrato (`docs/openapi.yaml`) já define os endpoints, o cookie `session` e o schema `User`; o web chama `/auth/steam/login` e `/me` por caminho relativo, passando pelo proxy do Vite em dev. Ver `proposal.md` para a motivação.

## Goals / Non-Goals

**Goals:**
- Login Steam funcional de ponta a ponta para poucos usuários (amigos).
- Um middleware de sessão que as próximas rotas (`/games`...) reutilizem.

**Non-Goals:**
- Interface `Provider` e sync (outra issue); o código específico de Steam fica isolado em `steam.go` para migrar depois.
- Renovação deslizante de sessão, múltiplos dispositivos listados, rate limiting, limpeza de sessões vencidas.

## Decisions

1. **Sessão opaca em tabela, não JWT.** Token aleatório de 32 bytes (`crypto/rand`, base64url) no cookie; no banco fica só o SHA-256. Permite logout real (apagar a linha) e vazamento do banco não entrega sessões. Alternativa: JWT assinado, descartado por não ter revogação e exigir segredo extra.
2. **Cookie `session`**: HttpOnly, SameSite=Lax, Path=/, validade de 30 dias, `Secure` quando `APP_URL` começa com `https://`. Lax é o que protege o `POST /auth/logout` contra CSRF, como o contrato afirma.
3. **OpenID 2.0 à mão (`check_authentication`).** O callback reenvia os parâmetros `openid.*` recebidos à Steam com `openid.mode=check_authentication` e exige `is_valid:true`. Antes, valida que `openid.return_to` é exatamente `APP_URL + /auth/steam/callback` e extrai o SteamID de `openid.claimed_id` com regex `^https://steamcommunity.com/openid/id/(\d{17})$`. A Steam invalida a asserção após uma verificação, o que cobre replay. Alternativa: biblioteca OpenID de terceiros, descartada para não adicionar dependência por ~60 linhas.
4. **Perfil via Steam Web API** com `STEAM_API_KEY`: `GetPlayerSummaries` (nome, avatar) e `GetOwnedGames`. `gameDetailsPublic` é verdadeiro quando a resposta de `GetOwnedGames` traz a chave `games`; resposta vazia significa detalhes privados. Heurística conhecida: quem é público mas tem zero jogos aparece como privado; aceitável. Se qualquer chamada falhar, o callback responde 500 e não cria sessão.
5. **Esquema** (migration `000002`): `users(id uuid pk default gen_random_uuid(), steam_id text unique not null, display_name text not null, avatar_url text, game_details_public bool not null, created_at timestamptz default now())` e `sessions(token_hash bytea pk, user_id uuid references users on delete cascade, expires_at timestamptz not null)`. Upsert por `steam_id` a cada login. Tokens de Steam de usuário não existem (OpenID não entrega), então nada a criptografar aqui.
6. **Configuração**: `APP_URL` (padrão `http://localhost:5173`, a origem que o navegador vê, usada como `realm`, `return_to` e destino do redirect final) e `STEAM_API_KEY` opcional na subida, para `make dev` e `/health` continuarem funcionando sem chave; o login responde 500 se faltar. Ambas entram em `env.example` e no `docker-compose.yml`.
7. **Testabilidade sem infraestrutura.** O cliente Steam (`verify`, `profile`) e o acesso ao banco (`userStore`: upsert de usuário, criar/buscar/apagar sessão) ficam atrás de interfaces pequenas, com HTTP real/pgx em produção e fakes em memória nos testes. Assim `make test` segue sem Docker; os handlers são testados com `httptest` e o SQL é conferido na verificação ponta a ponta com o Postgres do `make dev`.
8. **Proxy de dev**: o `bypass` do Vite devolve `index.html` para qualquer navegação com `Accept: text/html`, o que engoliria `/auth/steam/login` e o callback (ambos são navegações). `/auth` sai dessa regra e vai direto ao backend; `/me`, `/games` e `/health` mantêm o bypass.

## Risks / Trade-offs

- [Steam Web API fora do ar ou chave inválida bloqueia o login] → erro 500 claro; aceitável para o público atual.
- [`gameDetailsPublic` falso-negativo para quem tem zero jogos] → só mostra um aviso a mais.
- [Sessões vencidas acumulam na tabela] → são ignoradas na leitura; limpeza fica para quando houver volume (comentário `shortcut:` no código).
- [`APP_URL` errada quebra o `return_to` e todo login] → documentar no `env.example`; o callback rejeita retorno diferente com 400.
- [SQL sem teste automatizado] → verificação manual com Postgres real na tarefa de ponta a ponta.
