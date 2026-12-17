# Design

## Context

O backend é um único pacote `main` em `backend/cmd/server`. `steam.go` já tem `httpSteam` (`getJSON` com a chave sem vazá-la em erros) e `profile`, que chama `GetOwnedGames` só para deduzir `gameDetailsPublic`. `store.go` guarda usuários e sessões com pgx atrás de interface. O callback em `auth.go` faz upsert do usuário e abre a sessão. A tabela de jogos não existe; a interface `Provider` completa (issue 4) também não.

## Goals / Non-Goals

**Goals:**
- Gravar jogos e minutos de cada usuário Steam, com upsert idempotente.
- Isolar a lógica Steam atrás de uma `Provider` mínima, como manda o CLAUDE.md.

**Non-Goals:**
- Conquistas, snapshots de horas, job periódico, `GET /games`, remoção de jogos antigos.

## Decisions

1. **`Provider` mínima:** `type provider interface { games(ctx, externalUserID string) ([]game, error) }` onde `game{externalID, name, imageURL string; playtimeMinutes, playtime2WeeksMinutes int}`. A issue 4 acrescenta conquistas e tempo ao mesmo tipo; não se cria aqui fake nem registro de providers. Alternativa: esperar a issue 4, descartada porque bloquearia esta.
2. **Duas chamadas Steam:** `GetOwnedGames?include_appinfo=1` (nome, `playtime_forever`) e `GetRecentlyPlayedGames` (`playtime_2weeks`), unidas por appid. Se só a primeira vier sem `games`, o perfil é privado e `games()` devolve lista vazia sem erro (mesma heurística de `profile`). A segunda só é chamada com biblioteca não vazia.
3. **Imagem:** `https://cdn.cloudflare.steamstatic.com/steam/apps/{appid}/header.jpg`, derivada do appid (a resposta traz apenas hash de ícone pequeno). Fica em `games.image_url`, para outros providers preencherem o que tiverem.
4. **Esquema** (`000003_games`): `games(id uuid pk default gen_random_uuid(), user_id uuid not null references users on delete cascade, provider text not null, external_id text not null, name text not null, image_url text, playtime_minutes int not null, playtime_2weeks_minutes int not null default 0, updated_at timestamptz not null default now(), unique(user_id, provider, external_id))`. Minutos inteiros como a Steam entrega; a conversão para horas é do `GET /games`.
5. **Upsert em lote** numa transação (`pgx.Batch` com `ON CONFLICT (user_id, provider, external_id) DO UPDATE`). Jogos que sumiram da conta permanecem (shortcut registrado em comentário); a lista de jogos de um amigo raramente encolhe.
6. **Gatilho:** no callback, depois de `createSession`, chama-se `sync(ctx, user)` com timeout de 15 s; erro vai para o log e o login segue. Isso satisfaz "gravada no banco" sem criar endpoint novo (o contrato não muda) e deixa o job periódico da issue 8 reutilizar a mesma função. `sync` = `provider.games` + `store.upsertGames`.
7. **Testes sem infraestrutura:** `httptest` simulando a API Steam (biblioteca com/sem `games`, recentes, erro HTTP) e `gameStore` fake para o fluxo do callback; o SQL é conferido ponta a ponta no Postgres do `make dev`.

## Risks / Trade-offs

- [Login mais lento por esperar a Steam] → timeout de 15 s; aceitável para poucos usuários e some quando o job da issue 8 existir.
- [Perfil público com zero jogos parece privado] → nada gravado, sem dano.
- [Jogos removidos ficam no banco] → comentário `shortcut:`; limpar quando importar.
- [Biblioteca grande (milhares de jogos) em um batch só] → um round-trip no Postgres; suficiente para o público atual.
