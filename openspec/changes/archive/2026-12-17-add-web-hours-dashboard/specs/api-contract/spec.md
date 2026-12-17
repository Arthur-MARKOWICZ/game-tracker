# Spec Delta

## ADDED Requirements

### Requirement: Estatísticas de tempo jogado
O contrato SHALL descrever `GET /stats/playtime` autenticado por sessão, com resposta 200 contendo as horas por semana (início da semana e horas) e os jogos mais jogados, e respostas 401 no formato único de erro.

#### Scenario: Contrato válido
- **WHEN** `make lint-api` é executado
- **THEN** o contrato com `/stats/playtime` é aceito sem erros

#### Scenario: Resposta documentada
- **WHEN** um cliente lê o contrato
- **THEN** encontra os campos de `weeks` e `topGames` com tipos e obrigatoriedade
