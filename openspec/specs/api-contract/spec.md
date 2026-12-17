# api-contract Specification

## Purpose
Define o contrato HTTP entre backend, web e mobile em um único arquivo OpenAPI, para que os clientes e o servidor sejam construídos contra a mesma especificação.

## Requirements

### Requirement: Contrato OpenAPI válido
O repositório SHALL conter `docs/openapi.yaml` em OpenAPI 3.x que passa na validação de `make lint-api` sem erros.

#### Scenario: Contrato válido
- **WHEN** `make lint-api` é executado
- **THEN** o comando termina com código 0

#### Scenario: Contrato inválido
- **WHEN** o YAML contém uma referência `$ref` inexistente
- **THEN** `make lint-api` termina com código diferente de zero

### Requirement: Cobertura da Fase 1
O contrato MUST descrever os endpoints: `GET /health`, início e callback do login Steam, logout, perfil do usuário autenticado, lista de jogos, conquistas de um jogo e histórico de horas de um jogo.

#### Scenario: Endpoints presentes
- **WHEN** os caminhos do contrato são listados
- **THEN** existe uma operação para cada endpoint da Fase 1, cada uma com respostas de sucesso e de erro descritas

### Requirement: Autenticação por sessão
O contrato SHALL declarar um esquema de segurança por cookie de sessão, exigido em todos os endpoints exceto `/health` e o fluxo de login.

#### Scenario: Endpoint protegido
- **WHEN** um endpoint de perfil ou jogos é consultado no contrato
- **THEN** ele declara o cookie de sessão como segurança e uma resposta 401

### Requirement: Aviso de perfil Steam privado
O perfil do usuário MUST informar se os detalhes de jogos da Steam estão públicos, para que os clientes exibam o aviso no primeiro login.

#### Scenario: Perfil com detalhes privados
- **WHEN** o schema do perfil é consultado
- **THEN** há um campo booleano que indica se os "Detalhes do jogo" estão públicos

### Requirement: Lista de jogos filtrável e ordenável
A operação de lista de jogos SHALL aceitar filtro (`completed` para 100% de conquistas, `playing` para jogando agora) e ordenação, e cada jogo MUST trazer horas totais e percentual de conquistas.

#### Scenario: Parâmetros documentados
- **WHEN** a operação de lista de jogos é consultada
- **THEN** os parâmetros de filtro e ordenação estão definidos com seus valores permitidos, e o schema do jogo inclui horas e percentual de conquistas

### Requirement: Formato único de erro
Todas as respostas de erro do contrato, exceto o 503 de `/health` (que mantém `{"status":"unavailable"}`), SHALL usar o mesmo schema, com código e mensagem.

#### Scenario: Erro padronizado
- **WHEN** qualquer resposta 4xx ou 5xx, exceto o 503 de `/health`, é consultada no contrato
- **THEN** ela referencia o schema de erro compartilhado

### Requirement: Raridade e ocultação de conquistas
O schema de conquista SHALL informar a raridade global (percentual de jogadores que a desbloquearam) e se a conquista é oculta, além de ícone, desbloqueio e data.

#### Scenario: Schema de conquista
- **WHEN** o schema `Achievement` é consultado
- **THEN** ele inclui os campos de raridade global (0 a 100) e de conquista oculta

### Requirement: Estatísticas de tempo jogado
O contrato SHALL descrever `GET /stats/playtime` autenticado por sessão, com resposta 200 contendo as horas por semana (início da semana e horas) e os jogos mais jogados, e respostas 401 no formato único de erro.

#### Scenario: Contrato válido
- **WHEN** `make lint-api` é executado
- **THEN** o contrato com `/stats/playtime` é aceito sem erros

#### Scenario: Resposta documentada
- **WHEN** um cliente lê o contrato
- **THEN** encontra os campos de `weeks` e `topGames` com tipos e obrigatoriedade

### Requirement: Cobertura de amigos e comparação
`docs/openapi.yaml` SHALL descrever `GET /friends`, `GET /friends/requests`, `POST /friends/requests`, `POST /friends/requests/{userId}/accept`, `DELETE /friends/{userId}`, `GET /friends/{userId}/games`, `GET /friends/{userId}/shared-games` e `GET /friends/{userId}/shared-games/{gameId}/achievements`, com os schemas `Friend`, `FriendRequests`, `SharedGame` e `AchievementComparison` e as respostas 401, 404, 400 e 409 no formato de erro único. O contrato MUST continuar válido em `make lint-api`.

#### Scenario: Contrato válido
- **WHEN** `make lint-api` roda após a mudança
- **THEN** o comando termina sem erros

#### Scenario: Endpoints presentes
- **WHEN** o YAML é inspecionado
- **THEN** os oito caminhos e os quatro schemas acima existem
