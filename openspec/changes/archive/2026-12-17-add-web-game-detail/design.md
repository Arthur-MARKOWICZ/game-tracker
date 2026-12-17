# Design

## Context

O web usa React Router, TanStack Query e cliente tipado gerado do OpenAPI (`web/src/api/queries.ts`, `schema.d.ts`). O contrato não tem `GET /games/{id}`: os dados do cabeçalho vêm de `GET /games`, e as conquistas de `GET /games/{gameId}/achievements`. O backend ainda não implementa esses dois endpoints.

## Goals / Non-Goals

**Goals:** detalhe navegável a partir da biblioteca, reaproveitando `Cover`, `Progress`, `formatHours` e `formatPercent`.

**Non-Goals:** endpoints de leitura no backend, gráfico de horas (`/playtime`, issue #12), filtros/ordenação de conquistas.

## Decisions

- **Cabeçalho via cache da lista**: `useGames()` e `find` por `id`, sem novo endpoint. Compartilha o cache com a biblioteca (acesso direto por URL faz uma busca da lista). Alternativa descartada: adicionar `GET /games/{id}` ao contrato, que é mudança maior sem necessidade agora.
- **`useAchievements(gameId)`** em `queries.ts` com `unwrap`/`retry` já existentes; 404 vira "Jogo não encontrado" junto com o `find` vazio.
- **Navegação por `<Link>`**: `GameRow` e os cards da prateleira envolvem o conteúdo em link (teclado e acessibilidade nativos), sem `onClick` em `li`.
- **Separação em desbloqueadas/bloqueadas** em função pura em `lib/achievements.ts` (testável), ordenando desbloqueadas por `unlockedAt` desc e bloqueadas por raridade desc (mais fáceis primeiro).

## Risks / Trade-offs

- [Backend sem `/games` e `/games/{id}/achievements`] → testes do web usam mocks do contrato; a validação ponta a ponta depende da issue de endpoints de leitura, que deve ser proposta à parte.
- [Acesso direto refaz a lista inteira] → aceitável para o tamanho típico de biblioteca; o cache evita refetch na navegação normal.
