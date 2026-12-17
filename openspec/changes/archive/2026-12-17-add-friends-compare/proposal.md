# Proposal

## Why

O sistema é usado por um grupo de amigos, mas cada usuário só enxerga a própria biblioteca. Ver o progresso do outro e comparar conquistas de um mesmo jogo é o motivo de ter uma conta compartilhada (issue 17, Fase 3).

## What Changes

- Relação de amizade com pedido e aceite: um usuário envia pedido a outro pelo **SteamID** (identificador único e visível em `/me`); só após o aceite os dois passam a se ver.
- API para listar amigos, pedidos recebidos/enviados, aceitar, recusar/cancelar e desfazer amizade.
- API para ver a biblioteca de um amigo, listar jogos em comum (mesmo `provider` + jogo da plataforma) e comparar as conquistas de um jogo em comum lado a lado.
- Web: tela de amigos (adicionar, pedidos, lista), biblioteca do amigo e tela de comparação de um jogo.
- Android: as mesmas telas em Compose, consumindo a mesma API.
- `docs/openapi.yaml` ganha os endpoints antes do código (regra do projeto).
- Fora do escopo: importar amigos da Steam, convite por link, notificações, bloqueio de usuários, comparar jogos de plataformas diferentes, comparar mais de dois usuários.

## Capabilities

### New Capabilities
- `friendships`: ciclo de vida da amizade (pedir, aceitar, recusar/cancelar, remover) e listagens de amigos e pedidos.
- `friend-comparison-api`: leitura da biblioteca de um amigo, jogos em comum e comparação de conquistas de um jogo, restritas a amigos aceitos.
- `web-friends`: telas web de amigos, biblioteca do amigo e comparação.
- `android-friends`: telas Android equivalentes.

### Modified Capabilities
- `api-contract`: o contrato passa a cobrir os endpoints de amigos e comparação.

## Impact

- `docs/openapi.yaml`: novos paths e schemas (`Friend`, `FriendRequests`, `SharedGame`, `AchievementComparison`).
- `backend/migrations`: nova tabela `friendships`.
- `backend/cmd/server`: novo handler/store de amigos, rotas em `main.go`; reaproveita `listGames` e leitura de conquistas.
- `web/src`: novas páginas e queries; regenerar `schema.d.ts` (`npm run gen:api`).
- `mobile/app`: novas telas e chamadas no `Backend`.
- Privacidade: aceitar um pedido expõe ao amigo a biblioteca, horas e conquistas; nada além disso (sem tokens, sem `xuid`, sem usernames de integrações).
