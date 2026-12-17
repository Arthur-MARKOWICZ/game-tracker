# Design

## Context

O RA (issue 14) já abriu o caminho: `provider` por usuário, `user_tokens` cifrada, `playedGameIDs` inclui todo jogo não-Steam, `upsertGames` só grava snapshot para Steam, job sincroniza cada provider de forma independente. O Xbox reaproveita tudo isso; muda só o cliente e as colunas de identidade.

OpenXBL (`https://api.xbl.io`, header `X-Authorization: <key>`), verificado nas páginas públicas: `GET /v2/account` (gamertag, XUID), `GET /v2/achievements/player/{xuid}/{titleId}` (progresso por conquista, data, gamerscore, raridade, paginação por continuation token), 429 ao estourar 150 req/h (plano grátis), e os termos proíbem compartilhar chaves e burlar limites. **Não verificado** (doc em JS): path e campos da lista de títulos jogados ("title history"/"recent titles") e nomes exatos dos campos de conquista.

## Goals / Non-Goals

**Goals:** Xbox na mesma biblioteca com conquistas e % de 100%, respeitando o limite de requisições.

**Non-Goals:** OAuth/Azure, UI de credenciais, tempo jogado, limpeza de jogos removidos, amigos.

## Decisions

- **Autorização**: o usuário cola a própria API key do OpenXBL (como no RA). Cada pessoa usa a chave e a cota dela, o que cumpre "cada amigo autoriza a própria conta" sem Azure app nem segredo do projeto. Alternativa descartada: OAuth via app Azure do projeto (mais código, segredo extra, callback).
- **Armazenamento**: chave em `user_tokens` (provider `xbox`); `users.xbox_xuid` e `users.xbox_gamertag` (não são segredo; job e `GET /me` precisam sem decifrar). Conectado = xuid presente. O `externalUserID` do contrato é o XUID.
- **Validação**: `GET /v2/account`; 401/403 → `errXboxInvalid` (422 `invalid_credentials`); rede/5xx/429 → 502. Erros nunca carregam a chave (header, não URL).
- **Jogos**: lista de títulos do OpenXBL (endpoint a confirmar na implementação, ver risco); id externo = titleId, nome e imagem do título; minutos 0.
- **Conquistas**: `achievements/player/{xuid}/{titleId}` seguindo continuation token; desbloqueada pelo estado/data de desbloqueio; raridade pelo percentual informado; título sem conquistas → lista vazia. Conquistas secretas: `hidden` conforme o campo da API.
- **Limite de requisições**: 1 req para jogos + 1+ por título dá facilmente >150 req/h. Ao receber 429, o cliente marca a rodada como limitada e as chamadas seguintes falham sem ir à rede (sem apagar nada); títulos restantes entram na próxima rodada (job a cada 6h). Sync ao conectar tenta o que a cota permitir. Alternativa descartada: backoff dormindo até a próxima hora (prende goroutine).
- **Job/conexão**: Xbox entra como terceiro provider no loop existente, falhas isoladas.
- **Contrato**: `docs/openapi.yaml` muda primeiro (paths, `xboxGamertag` em `User`, enum `provider`).
- **Testes**: só automatizados com `httptest` e fixtures (sem conta/chave real): provider, handlers, 429, store com Postgres onde já existir.

## Risks / Trade-offs

- [Paths/campos do OpenXBL diferentes do assumido] → fixtures isoladas em um único arquivo e parser em um único ponto; sem conta real, a validação ao vivo fica pendente (follow-up).
- [Cota de 150 req/h] → 1 worker, parada em 429, retomada na próxima rodada; bibliotecas grandes completam em várias rodadas.
- [Microsoft limita por usuário/título independente do plano] → tratado como falha do provider, logada.
- [Jogos Xbox com 0 h distorcem "mais jogados"] → aceito, igual ao RA.
