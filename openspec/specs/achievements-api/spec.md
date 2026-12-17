# achievements-api Specification

## Purpose
Expõe pela API as conquistas de um jogo do usuário autenticado, com estado de desbloqueio e raridade, para a tela de detalhe de web, desktop e mobile.

## Requirements

### Requirement: Conquistas de um jogo
`GET /games/{gameId}/achievements` SHALL devolver um array JSON com as conquistas do jogo do dono da sessão no formato `Achievement` do contrato, ordenadas por nome; jogo sem conquistas sincronizadas recebe `[]`. Sem sessão válida MUST responder 401.

#### Scenario: Jogo com conquistas
- **WHEN** o dono de um jogo com 3 conquistas chama a rota com sessão válida
- **THEN** a resposta é 200 com 3 itens ordenados por nome

#### Scenario: Jogo sem conquistas
- **WHEN** o dono de um jogo sem conquistas sincronizadas chama a rota
- **THEN** a resposta é 200 com `[]`

#### Scenario: Sem sessão
- **WHEN** a rota é chamada sem cookie de sessão válido
- **THEN** a resposta é 401

### Requirement: Campos de cada conquista
Cada item SHALL trazer `id` (nome interno da conquista), `name`, `description` (omitida se vazia), `iconUrl` (omitido se não houver), `unlocked`, `unlockedAt` (nulo quando bloqueada), `hidden` e `rarityPercent` com no máximo 2 casas decimais.

#### Scenario: Conquista desbloqueada
- **WHEN** uma conquista foi desbloqueada em 2026-03-01T10:00:00Z
- **THEN** `unlocked` é verdadeiro e `unlockedAt` é essa data em formato RFC 3339

#### Scenario: Conquista bloqueada
- **WHEN** uma conquista não foi desbloqueada
- **THEN** `unlocked` é falso e `unlockedAt` é nulo

#### Scenario: Raridade
- **WHEN** a raridade gravada é 12,3
- **THEN** `rarityPercent` é 12.3, sem ruído de ponto flutuante

### Requirement: Isolamento por usuário
A rota MUST responder 404 no formato de erro do contrato quando o jogo não existe, pertence a outro usuário ou `gameId` não é um UUID válido, sem revelar se o jogo existe para outro usuário.

#### Scenario: Jogo de outro usuário
- **WHEN** um usuário chama a rota com o `gameId` de um jogo de outro usuário
- **THEN** a resposta é 404

#### Scenario: Identificador inválido
- **WHEN** a rota é chamada com `gameId` igual a `abc`
- **THEN** a resposta é 404, não 500
