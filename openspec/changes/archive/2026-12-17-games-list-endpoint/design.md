# Design

## Context

O contrato já descreve `GET /games` e o schema `Game`. A tabela `games` tem `playtime_minutes`, `playtime_2weeks_minutes`, `achievements_unlocked`, `achievements_total` e `completion_percent` (nulo sem conquistas). Rotas protegidas usam `auth.require` e `writeErr`; `GET /stats/playtime` é o modelo de handler + store em `stats.go`/`store.go`. O web filtra e ordena no cliente e ignora os parâmetros.

## Goals / Non-Goals

**Goals:** cumprir o contrato de `GET /games` com o menor código, no padrão de `stats.go`.

**Non-Goals:** rotas de conquistas e de histórico de horas; paginação; mudar o web.

## Decisions

1. **Handler em `games.go` com um método `listGames(ctx, userID)` no `pgStore`**, atrás de uma interface pequena para teste com fake, como `statsHandler`. Alternativa: SQL diferente por combinação de parâmetros; descartada.
2. **Filtro e ordenação em Go sobre a lista carregada**, não em SQL: uma biblioteca tem centenas de jogos, a consulta é uma só e a regra "sem percentual no fim" fica testável sem banco. A lista sempre vem de `ORDER BY name` para ordem estável.
3. **`playingNow` = `playtime_2weeks_minutes > 0`**, igual ao texto do contrato ("jogado recentemente"). `hoursPlayed` = `playtime_minutes / 60`.
4. **`completion_percent` numeric → `*float64`** (`omitempty` não serve: o contrato manda nulo explícito, então o campo sai como `null`). `imageUrl` omitido quando vazio.
5. **400 usa `writeErr` com código `invalid_query`.**

## Risks / Trade-offs

- [Filtro/ordenação em memória não escala a milhares de jogos] → aceitável para bibliotecas pessoais; comentário `shortcut:` no código.
- [Rotas de conquistas/histórico seguem 404] → declarado fora de escopo; a página de detalhe do web continua quebrada até outra change.
