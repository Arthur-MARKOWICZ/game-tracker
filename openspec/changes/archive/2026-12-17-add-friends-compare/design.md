# Design

## Context

- Usuários vêm do login Steam (`users.steam_id` único); `games` é por usuário com `UNIQUE (user_id, provider, external_id)`; `achievements` é por `game_id` com chave `api_name`.
- Rotas autenticadas usam `a.require(handler)`; `gameDetail` já devolve 404 sem revelar dados alheios, e `listGames` devolve `gameView`.
- Contrato em `docs/openapi.yaml` muda antes do código; web gera tipos via `openapi-typescript`.

## Goals / Non-Goals

**Goals:**
- Menor modelo que permita pedido/aceite e leitura restrita a amigos.
- Reaproveitar `listGames` e a leitura de conquistas existentes.

**Non-Goals:**
- Bloqueio, notificações, convites por link, grupos, cache de comparação.

## Decisions

1. **Uma tabela `friendships (requester_id, addressee_id, status, created_at)`** com `status` em `pending|accepted`, `PRIMARY KEY (requester_id, addressee_id)` e `CHECK (requester_id <> addressee_id)`. Alternativa: duas linhas por amizade aceita (simplifica consulta, duplica estado). Descartada: uma linha só, consultada com `OR` nos dois sentidos, e um índice em `addressee_id`.
2. **Pedido cruzado vira aceite.** Se B pede a A enquanto A já tem pedido pendente para B, a amizade vira `accepted` em vez de gerar 409. Evita beco sem saída entre dois usuários que se adicionam ao mesmo tempo. Implementado numa transação com `pg_advisory_xact_lock` do par (serializa pedidos simultâneos), um `SELECT` da relação existente e então `INSERT` ou `UPDATE` do sentido inverso.
3. **Identificador do alvo é o SteamID** (`POST /friends/requests {steamId}`). Nome de exibição não é único. Usuário inexistente → 404 genérico; o pedido a si mesmo → 400. Não há enumeração além de saber se um SteamID tem conta.
4. **Rotas por id de usuário do amigo** (`/friends/{userId}/...`): `GET /friends/{userId}/games` (reusa `listGames` com o id do amigo), `GET /friends/{userId}/shared-games`, `GET /friends/{userId}/shared-games/{gameId}/achievements` onde `gameId` é o jogo **do usuário logado**. Todas exigem amizade `accepted`; caso contrário 404 (não revela se o usuário existe).
5. **"Jogo em comum" = mesmo `provider` e mesmo `external_id`**. A comparação de conquistas casa por `api_name`. Jogos de plataformas diferentes nunca casam, mesmo com o mesmo nome (o nome não é confiável).
6. **Comparação feita em uma query/duas listas**: carrega conquistas dos dois `game_id` e junta em Go por `api_name`; ordem por raridade crescente (mais raras primeiro) igual à tela de detalhe. Conquista que só um dos lados tem (jogo atualizado) aparece com o outro lado `unlocked=false`.
7. **Remover amizade e recusar/cancelar são o mesmo `DELETE /friends/{userId}`**: apaga a linha em qualquer sentido e qualquer status; idempotente, 404 se não existir linha. Aceitar é `POST /friends/requests/{userId}/accept`, permitido só ao destinatário.
8. **Clientes**: web adiciona rotas `/friends`, `/friends/:userId`, `/friends/:userId/games/:gameId`; Android adiciona rotas no back stack existente. Ambos usam só a API; sem lógica de amizade local.

## Risks / Trade-offs

- [Aceitar expõe horas e conquistas, inclusive de jogos que o usuário preferiria esconder] → texto explicativo no pedido e no aceite; sem controle por jogo nesta change (anotado como fora de escopo).
- [Enumeração de SteamIDs por pedidos] → exige sessão e a resposta não distingue "sem conta" de outros erros além do 404; aceitável para grupo pequeno, sem rate limit adicional.
- [Comparação só entre jogos sincronizados nos dois lados] → jogo ausente do amigo retorna 404 e a UI lista só os em comum.
- [Dado do amigo pode estar defasado] → mostrar o horário da última sincronização fica fora; polling já é a regra do projeto.

## Migration Plan

Migration `000009_friendships` aditiva, aplicada no startup; rollback com o `.down.sql` (`DROP TABLE friendships`). Clientes antigos não são afetados.
