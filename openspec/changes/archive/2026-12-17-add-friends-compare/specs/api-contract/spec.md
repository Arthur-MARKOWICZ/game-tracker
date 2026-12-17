# Spec Delta

## ADDED Requirements

### Requirement: Cobertura de amigos e comparação
`docs/openapi.yaml` SHALL descrever `GET /friends`, `GET /friends/requests`, `POST /friends/requests`, `POST /friends/requests/{userId}/accept`, `DELETE /friends/{userId}`, `GET /friends/{userId}/games`, `GET /friends/{userId}/shared-games` e `GET /friends/{userId}/shared-games/{gameId}/achievements`, com os schemas `Friend`, `FriendRequests`, `SharedGame` e `AchievementComparison` e as respostas 401, 404, 400 e 409 no formato de erro único. O contrato MUST continuar válido em `make lint-api`.

#### Scenario: Contrato válido
- **WHEN** `make lint-api` roda após a mudança
- **THEN** o comando termina sem erros

#### Scenario: Endpoints presentes
- **WHEN** o YAML é inspecionado
- **THEN** os oito caminhos e os quatro schemas acima existem
