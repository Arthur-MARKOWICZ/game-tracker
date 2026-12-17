# playtime-stats Specification

## Purpose
Entrega ao usuário o tempo jogado por semana e os jogos mais jogados, derivados dos snapshots de tempo.

## Requirements

### Requirement: Horas por semana
O sistema SHALL calcular, para o usuário autenticado, as horas jogadas em cada uma das últimas 12 semanas (segunda a domingo, UTC, incluindo a atual) como a diferença entre o maior total de snapshot da semana e o total anterior do jogo, somando todos os jogos. Semanas sem jogo MUST aparecer com 0 e o resultado MUST estar em ordem cronológica.

#### Scenario: Crescimento na semana
- **WHEN** um jogo tem snapshot de 60 min na semana anterior e 150 min nesta semana
- **THEN** esta semana soma 1,5 h para o jogo

#### Scenario: Primeiro snapshot do jogo
- **WHEN** o jogo só tem snapshots a partir desta semana
- **THEN** o primeiro snapshot é a linha de base e não conta como horas jogadas

#### Scenario: Semana sem snapshots
- **WHEN** nenhum jogo mudou de tempo numa semana
- **THEN** a semana aparece com 0 horas

#### Scenario: Total que diminui
- **WHEN** o total de um snapshot é menor que o anterior
- **THEN** a diferença é tratada como 0, nunca negativa

### Requirement: Jogos mais jogados
O sistema SHALL listar até 5 jogos do usuário com mais horas totais, em ordem decrescente, cada um com id, nome, capa (quando houver) e horas.

#### Scenario: Mais de cinco jogos
- **WHEN** o usuário tem 8 jogos com horas
- **THEN** a lista traz os 5 de maior tempo, do maior para o menor

#### Scenario: Jogos sem horas
- **WHEN** o usuário só tem jogos com 0 horas
- **THEN** a lista de jogos mais jogados vem vazia

### Requirement: Isolamento por usuário
O endpoint MUST exigir sessão válida (401 sem ela) e MUST considerar apenas jogos e snapshots do usuário autenticado.

#### Scenario: Sem sessão
- **WHEN** a requisição não tem sessão válida
- **THEN** a resposta é 401 no formato de erro do contrato

#### Scenario: Dados de outro usuário
- **WHEN** outro usuário tem snapshots no banco
- **THEN** eles não afetam as horas nem o ranking do usuário autenticado
