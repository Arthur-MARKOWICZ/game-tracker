# Design

## Context

Contrato e schemas (`Achievement`, `PlaytimePoint`, resposta `NotFound`) já existem. Tabelas: `achievements (game_id, api_name, name, description, icon_url, hidden, rarity_percent real, unlocked, unlocked_at)` e `playtime_snapshots (game_id, captured_at, playtime_minutes)` com índice `(game_id, captured_at)`; `games.id` é uuid e `games.user_id` o dono. O padrão de rota protegida é `a.require` + handler + interface de store pequena (`stats.go`, `games.go`).

## Goals / Non-Goals

**Goals:** cumprir o contrato das duas rotas com o menor código, no padrão existente.

**Non-Goals:** paginação, mudar o web, novos filtros.

## Decisions

1. **Um arquivo `game_detail.go` com dois handlers** que compartilham a checagem de posse. Alternativa: um arquivo por rota; descartada, o código é curto e quase idêntico.
2. **Posse e leitura numa consulta só por rota**: `... FROM achievements a JOIN games g ON g.id = a.game_id WHERE g.id = $1 AND g.user_id = $2`. Como lista vazia e jogo inexistente seriam indistinguíveis, o store primeiro faz `gameOwned(ctx, userID, gameID) (bool, error)` (`SELECT 1 FROM games WHERE id=$1 AND user_id=$2`) e só então lê. Duas consultas simples, sem lógica extra no SQL.
3. **UUID inválido vira 404 no handler** (validação com `uuid` da lib já usada pelo pgx ou regex estrita) antes de ir ao banco, para o cast do Postgres não gerar 500. Alternativa: tratar o erro 22P02 do pgx; mais frágil.
4. **`rarityPercent`: `round(rarity_percent::numeric, 2)::float8`** para evitar `12.300000190734863` (coluna `real`).
5. **Campos opcionais**: `description` e `iconUrl` omitidos quando vazios (`omitempty`); `unlockedAt` é `*time.Time` sem `omitempty`, saindo `null`.
6. **Ordem**: conquistas `ORDER BY name, api_name`; pontos `ORDER BY captured_at, id`. `hoursPlayed` = minutos / 60, reaproveitando `hoursAndPlaying` de `games.go` ou divisão direta.

## Risks / Trade-offs

- [Duas consultas por requisição] → custo irrelevante para uso pessoal.
- [Histórico sem limite cresce com o tempo, um snapshot por sync de 6h] → ~1.460 pontos/ano por jogo, aceitável; paginar/decimar só se necessário (`shortcut:` no código).
