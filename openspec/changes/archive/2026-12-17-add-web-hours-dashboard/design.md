# Design

## Context

`playtime_snapshots(game_id, captured_at, playtime_minutes)` já recebe um snapshot por jogo a cada sync (total acumulado, não delta). O backend só tem rotas de auth e `/health`; `/games` e conquistas existem no contrato e no web, mas não no backend. `/games/{id}/playtime` está no contrato sem implementação. O web usa `openapi-fetch` com tipos gerados e React Query; não há biblioteca de gráficos.

## Goals / Non-Goals

**Goals:**
- Um endpoint que entrega o necessário ao dashboard, com a lógica de semanas testada.
- Gráfico sem dependência nova.

**Non-Goals:**
- Implementar `/games`, conquistas ou `/games/{id}/playtime` no backend.
- Períodos configuráveis, fusos horários por usuário, gráfico por jogo.

## Decisions

- **Endpoint único `GET /stats/playtime`** devolve `{ weeks: [{ weekStart, hours }], topGames: [{ id, name, imageUrl?, hours }] }`. Alternativa descartada: reutilizar `/games` para o ranking, porque ele não existe no backend e o dashboard ficaria bloqueado.
- **Cálculo em Go, consulta simples em SQL.** `store` devolve, por jogo e semana (UTC, `date_trunc('week')`), o maior `playtime_minutes` das últimas 13 semanas, mais o total anterior à janela (última linha antes dela) como linha de base. Uma função pura `weeklyHours(rows, now)` faz as diferenças, zera negativos e preenche semanas vazias. Isso permite teste de tabela sem banco. Alternativa: window functions em SQL, mais difícil de testar e ler.
- **Primeiro snapshot é linha de base**: o Steam informa o total de uma vida; contar o primeiro valor como "horas da semana" distorceria o gráfico.
- **Semana segunda–domingo em UTC**: igual ao `date_trunc('week')` do Postgres; fuso do usuário fica fora de escopo.
- **Top 5 por `games.playtime_minutes`** (total atual), não pelos snapshots.
- **Gráfico em SVG inline** com barras `<rect>`, escala pelo maior valor, `role="img"` com `aria-label` e uma tabela/lista visualmente oculta com os valores. Alternativa descartada: biblioteca de gráficos (peso e dependência para um gráfico de barras).
- **Rota `/dashboard`** reaproveita o padrão de `GamePage` (401 → `/login`, retry, estados), com hook `usePlaytimeStats` em `queries.ts`.

## Risks / Trade-offs

- Semana atual é parcial e cresce a cada sync; aceitável e comum em dashboards.
- Granularidade depende da frequência do job: horas jogadas entre dois syncs caem na semana do snapshot mais recente.
- Se `/games` seguir sem backend, a biblioteca continua sem dados reais; o dashboard funciona independente dela.
