# Design

## Context

O código atual é Steam-only mas já tem as peças certas: interface `provider` (`games`, `achievements`), `games`/`achievements` com coluna `provider`, `user_tokens` cifrada por (usuário, provider) e `syncAchievements`. Pontos que assumem Steam: `syncAchievements` passa `u.SteamID` ao provider, `playedGameIDs` ignora jogos com 0 minutos, `upsertGames` grava snapshot de todo jogo, e o job só roda com `STEAM_API_KEY`. O login continua sendo só Steam; o RA é uma conta ligada depois.

API RA usada (web API v1, `https://retroachievements.org/API/`, autenticada por `z`=username e `y`=API key do próprio usuário): `API_GetUserProfile.php` (validar), `API_GetUserCompletionProgress.php` (jogos paginados, com `MaxPossible`/`NumAwarded`) e `API_GetGameInfoAndUserProgress.php` (conquistas do jogo, `DateEarned`, `NumAwarded`, `NumDistinctPlayers`). Detalhes de campos a confirmar contra a resposta real na implementação.

## Goals / Non-Goals

**Goals:** RA entrando pelo mesmo caminho de sync/armazenamento da Steam; mudar só o necessário nos pontos Steam-específicos.

**Non-Goals:** UI de credenciais, tempo jogado, limpeza de jogos removidos, login via RA, hardcore vs softcore separados.

## Decisions

- **Credenciais**: chave em `user_tokens` (provider `retroachievements`, já cifrada) e username em nova coluna `users.retroachievements_username` (não é segredo e `GET /me`/job precisam dele sem decifrar). Conectado = username presente. Alternativa descartada: JSON `{username,key}` cifrado, que obrigaria decifrar para saber se há conexão.
- **Validação na conexão** com `API_GetUserProfile`: evita gravar credencial inútil. Chave inválida → 422; falha de rede/5xx do RA → 502. A ordem é validar, gravar chave, gravar username.
- **Provider por usuário**: o cliente RA é criado por sync com (username, key) lida do banco; o parâmetro `externalUserID` do contrato vira o username. `syncAchievements` passa a receber o id externo em vez de ler `u.SteamID`. Alternativa descartada: cliente global com chave no env — o RA usa a chave de cada usuário.
- **Jogos**: `API_GetUserCompletionProgress` com paginação (`c=500`); `Title`, `ImageIcon` (prefixo `https://media.retroachievements.org`). Minutos 0. Jogos sem conquistas ganhadas já vêm nessa lista; por isso `playedGameIDs` passa a incluir todo jogo de provider diferente de `steam` (hoje filtra `playtime_minutes > 0`).
- **Snapshots**: `upsertGames` só grava snapshot quando `provider = 'steam'`; snapshots de 0 minutos para RA só inflariam a tabela e o dashboard.
- **Conquistas**: raridade = `NumAwarded / NumDistinctPlayers * 100`; desbloqueada se `DateEarned` presente (data em UTC); ícone `https://media.retroachievements.org/Badge/<BadgeName>.png`, e `_lock` quando bloqueada. Conquistas ocultas do RA não existem: `hidden=false`.
- **Job**: o loop existente (ainda ligado a `STEAM_API_KEY` e `SYNC_INTERVAL`, para não mudar a spec de `periodic-sync`) executa, por usuário, Steam e depois RA (se há username), cada um com seu erro logado; a falha de um não aborta o outro. O RA ao conectar reaproveita as mesmas funções, com conquistas em goroutine como no login.
- **Contrato**: `docs/openapi.yaml` muda primeiro (novos paths, `retroachievementsUsername` em `User`, enum de `provider`).
- **Testes**: servidor RA falso com `httptest` (como em `steam_test.go`) para provider e handlers; teste de integração do store com Postgres onde já existir (`store_db_test.go`).

## Risks / Trade-offs

- [Campos da API RA diferentes do assumido] → fixtures de teste a partir de respostas reais antes de fechar o parser.
- [Rate limit do RA com 5 workers] → reaproveitar `achievementWorkers`; reduzir para o RA se aparecer 429 (já há `shortcut:` para 429 no job).
- [Sem `STEAM_API_KEY` o RA não sincroniza periodicamente] → aceito para manter a spec de `periodic-sync`; sync ao conectar continua funcionando.
- [Jogos RA com 0 h distorcem `hours`, "mais jogados" e `playing`] → aceito, documentado; o dashboard já ignora jogos com 0 minutos.
- [Usuário só RA não existe: login é Steam] → fora do escopo.
