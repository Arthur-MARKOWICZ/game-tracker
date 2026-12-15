# Design

## Context

Existe só `GET /health` (spec `backend-runtime`). O contrato é escrito antes do código (regra do projeto). A issue 04 deixa "cookie ou JWT" em aberto; o contrato precisa fixar uma escolha.

## Goals / Non-Goals

**Goals:**
- Um único `docs/openapi.yaml` que web e mobile usam como fonte da verdade.
- Cobrir a Fase 1 e ser validável por linha de comando.

**Non-Goals:**
- Implementar endpoints, gerar clientes, paginação, endpoints das fases 2 e 3.

## Decisions

- **OpenAPI 3.0.3, não 3.1**: melhor suporte nos geradores de cliente TypeScript e Kotlin.
- **Sessão por cookie HttpOnly** (`session`), não JWT: o servidor invalida no logout, nada fica em localStorage, e o mobile guarda o cookie com o cookie jar do cliente HTTP. Assumido aqui; a issue 04 implementa.
- **Rotas**: `/health`, `/auth/steam/login` (302 para a Steam), `/auth/steam/callback` (cria sessão, 302 para a web), `/auth/logout`, `/me`, `/games`, `/games/{gameId}/achievements`, `/games/{gameId}/playtime`. Sem prefixo `/api` ou `/v1`: menor solução; versionar quando houver quebra.
- **`/games` sem paginação**: bibliotecas Steam têm centenas de jogos, a resposta cabe em uma chamada. Query: `filter=completed|playing`, `sort=name|hours|completion` e `order=asc|desc`.
- **Jogo com `provider`** (enum só com `steam` por ora): evita quebrar o contrato quando entrarem outros Providers.
- **Erro**: `{ "error": { "code": "...", "message": "..." } }`, reutilizado via `components/responses`.
- **Validação**: `make lint-api` roda `npx --yes @redocly/cli lint docs/openapi.yaml`. Alternativa descartada: adicionar `package.json` na raiz só para isso.

## Risks / Trade-offs

- [Cookie complica o app Android] → cookie jar do OkHttp resolve; reavaliar JWT se surgir bloqueio na issue do mobile.
- [Sem paginação] → adicionar `limit/offset` de forma compatível se a lista crescer.
- [`npx` exige Node e rede] → só o desenvolvedor usa, nada entra no build do backend.
