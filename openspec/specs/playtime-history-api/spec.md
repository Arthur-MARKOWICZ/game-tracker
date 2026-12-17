# playtime-history-api Specification

## Purpose
Expõe pela API o histórico de tempo jogado de um jogo, derivado dos snapshots gravados a cada sincronização, para gráficos de evolução em web, desktop e mobile.

## Requirements

### Requirement: Histórico de horas de um jogo
`GET /games/{gameId}/playtime` SHALL devolver um array JSON de pontos `PlaytimePoint` (`capturedAt`, `hoursPlayed`) do jogo do dono da sessão, um por snapshot, em ordem cronológica crescente; jogo sem snapshots recebe `[]`. Sem sessão válida MUST responder 401.

#### Scenario: Jogo com snapshots
- **WHEN** o dono de um jogo com snapshots de 60 e 150 minutos chama a rota
- **THEN** a resposta é 200 com dois pontos, do mais antigo ao mais recente, com `hoursPlayed` 1 e 2.5

#### Scenario: Jogo sem snapshots
- **WHEN** o dono de um jogo sem snapshots chama a rota
- **THEN** a resposta é 200 com `[]`

#### Scenario: Sem sessão
- **WHEN** a rota é chamada sem cookie de sessão válido
- **THEN** a resposta é 401

### Requirement: Isolamento por usuário no histórico
A rota MUST responder 404 no formato de erro do contrato quando o jogo não existe, pertence a outro usuário ou `gameId` não é um UUID válido.

#### Scenario: Jogo de outro usuário
- **WHEN** um usuário chama a rota com o `gameId` de um jogo de outro usuário
- **THEN** a resposta é 404

#### Scenario: Identificador inválido
- **WHEN** a rota é chamada com `gameId` igual a `abc`
- **THEN** a resposta é 404, não 500
