# Design

## Context

`steam.go` tem `httpSteam` com `getJSON` (injeta a chave sem vazá-la em erros) e `games()`; `provider` hoje só declara `games`. `store.go` tem `upsertGames` em batch/transação. O callback em `auth.go` chama `a.sync` (jogos) com timeout; `main.go` monta o `sync`. A tabela `games` (migration 000003) tem uma linha por usuário/plataforma/appid. O contrato já tem `completionPercent` e `achievementsUnlocked/Total` em `Game` e `Achievement` sem raridade.

## Goals / Non-Goals

**Goals:**
- Gravar conquistas, raridade global e percentual de conclusão por jogo.
- Cálculo do percentual numa função pura testada.
- Não atrasar nem quebrar o login.

**Non-Goals:**
- Endpoints de leitura, job periódico, histórico de conquistas, jogos sem tempo registrado.

## Decisions

1. **Três chamadas Steam por jogo**, nesta ordem: `ISteamUserStats/GetSchemaForGame/v2` (nome, descrição, ícone, `hidden`), depois, só se o esquema tiver conquistas, `GetPlayerAchievements/v1` (`achieved`, `unlocktime`) e `GetGlobalAchievementPercentagesForApp/v2` (`percent`). Consultar o esquema primeiro evita o erro HTTP 400 que a Steam devolve em `GetPlayerAchievements` para jogo sem estatísticas: "sem conquistas" vira caso normal, não exceção. As três são unidas pelo `apiname`. Alternativa: chamar o do usuário primeiro e tratar 400 como "sem conquistas", descartada por esconder erros reais.
2. **`provider` ganha `achievements(ctx, externalUserID, externalGameID) ([]achievement, error)`**, com `achievement{apiName, name, description, iconURL string; hidden, unlocked bool; unlockedAt *time.Time; rarityPercent float64}`. Ícone: `icon` (colorido) se desbloqueada, `icongray` se bloqueada.
3. **Percentual**: `completion(unlocked, total int) *float64` (nulo se `total == 0`), arredondado a 2 casas, em função pura com teste de tabela (0, parcial, 100, sem conquistas). Fica guardado em `games.completion_percent` para o filtro `completed` ser `= 100` em SQL; não há coluna booleana separada.
4. **Esquema** (`000004_achievements`): `games` ganha `achievements_unlocked int not null default 0`, `achievements_total int not null default 0`, `completion_percent numeric(5,2) null`. Tabela `achievements(game_id uuid references games on delete cascade, api_name text, name text not null, description text not null default '', icon_url text, hidden bool not null, rarity_percent real not null default 0, unlocked bool not null, unlocked_at timestamptz, primary key (game_id, api_name))`. Upsert idempotente com `ON CONFLICT (game_id, api_name)`; tudo de um jogo numa transação junto com o update das contagens.
5. **Ocultas**: a Steam omite a descrição de conquista oculta enquanto bloqueada; gravamos `hidden=true` e descrição vazia, e deixamos o cliente decidir o texto exibido.
6. **Gatilho**: após o `sync` de jogos no callback, uma goroutine com `context.Background()` e timeout próprio de 5 min busca conquistas dos jogos com `playtime_minutes > 0` (jogo nunca aberto raramente tem progresso; poupa chamadas), com concorrência limitada a 5 (`errgroup`/semáforo de canal). Erro por jogo vai para o log. Alternativa síncrona descartada: centenas de jogos × 3 chamadas estouram o timeout de 15 s do login. A goroutine reaproveita `a.syncAchievements`, pronto para o job da issue 8.
7. **Rarity**: o `percent` vem como número ou string conforme a versão da API; decodificar com `json.Number` tolerante.
8. **Testes**: `httptest` simulando os 3 endpoints (com conquistas, oculta, jogo sem conquistas, erro HTTP) e teste unitário de `completion`; o SQL é verificado no Postgres do `make dev`.

## Risks / Trade-offs

- [Rate limit da Steam com bibliotecas grandes] → concorrência 5 e erro por jogo apenas logado; o próximo login/job completa o que faltou.
- [Goroutine perdida se o processo reiniciar] → sem dano; nada é parcialmente gravado por jogo (transação).
- [Jogo sem tempo registrado ignorado] → comentário `shortcut:`; revisar se aparecer conquista em jogo com 0 min.
- [Conquistas removidas pela Steam ficam no banco] → `shortcut:`; limpar quando importar.
