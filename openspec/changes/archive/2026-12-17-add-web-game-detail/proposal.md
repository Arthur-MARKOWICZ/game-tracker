# Proposal

## Why

A biblioteca mostra só o resumo de cada jogo (horas e %). Falta a tela de detalhe com a barra de progresso e a lista de conquistas (desbloqueadas/bloqueadas, raridade), que é o objetivo da issue #11 do backlog.

## What Changes

- Nova rota `/games/:gameId` no web com cabeçalho do jogo (capa, nome, horas, barra e % de conquistas) e a lista de conquistas vinda de `GET /games/{gameId}/achievements` (já definido em `docs/openapi.yaml`; o contrato não muda).
- Conquistas desbloqueadas e bloqueadas em seções separadas, cada uma com ícone, nome, descrição e raridade global; conquistas ocultas bloqueadas sem descrição mostram um texto neutro.
- Cada linha da biblioteca e cada card da prateleira passa a navegar para o detalhe; o detalhe tem link de volta à biblioteca.
- Estados de carregando, erro com "Tentar de novo", jogo inexistente (404) e sessão expirada (401 → login).

## Capabilities

### New Capabilities
- `web-game-detail`: tela de detalhe do jogo no web, com progresso e conquistas.

### Modified Capabilities
- `web-games-library`: linhas e cards da biblioteca passam a ser links para o detalhe do jogo.

## Impact

- `web/`: nova página, hook `useAchievements`, componente de conquista, rota em `App.tsx`, links em `GameParts.tsx`, estilos e testes (Vitest).
- Sem mudança em `docs/openapi.yaml` nem no backend. Atenção: o backend ainda não serve `GET /games` nem `GET /games/{gameId}/achievements` (só `/me` e auth); o web é construído e testado contra o contrato, e os endpoints de leitura ficam fora desta change.
