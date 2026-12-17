# steam-achievements-sync Specification

## Purpose
Mantém no banco as conquistas de cada jogo Steam do usuário, com raridade global e percentual de conclusão, para que a API e os clientes leiam dados locais.

## Requirements

### Requirement: Gravação das conquistas
A sincronização SHALL gravar, para cada jogo Steam do usuário que tem conquistas, uma linha por conquista com nome, descrição, ícone, se é oculta, raridade global (percentual de jogadores que a desbloquearam), se está desbloqueada e quando.

#### Scenario: Jogo com conquistas
- **WHEN** um jogo tem 3 conquistas no esquema e o usuário desbloqueou 2
- **THEN** existem 3 linhas para o jogo, 2 desbloqueadas com data e 1 bloqueada sem data, cada uma com ícone e raridade

#### Scenario: Conquista oculta
- **WHEN** o esquema marca uma conquista como oculta e a Steam não informa descrição
- **THEN** a linha é gravada como oculta, com descrição vazia, e a sincronização não falha

#### Scenario: Sincronização repetida
- **WHEN** o usuário é sincronizado de novo e desbloqueou mais uma conquista
- **THEN** não surgem linhas duplicadas e a conquista passa a constar como desbloqueada

### Requirement: Percentual de conclusão por jogo
Cada jogo SHALL guardar o número de conquistas desbloqueadas, o total e o percentual de conclusão (desbloqueadas ÷ total × 100). O percentual MUST ser nulo quando o jogo não tem conquistas, e 100 indica jogo completo.

#### Scenario: Jogo em andamento
- **WHEN** o usuário desbloqueou 5 de 20 conquistas
- **THEN** o jogo guarda 5, 20 e percentual 25

#### Scenario: Jogo completo
- **WHEN** o usuário desbloqueou 20 de 20 conquistas
- **THEN** o percentual do jogo é 100

#### Scenario: Jogo sem conquistas
- **WHEN** o esquema do jogo não tem conquistas
- **THEN** o jogo guarda total 0 e percentual nulo, e nenhuma linha de conquista é criada

### Requirement: Sincronização em segundo plano e tolerante a falhas
O login MUST NOT esperar nem falhar por causa da sincronização de conquistas, e a falha em um jogo MUST NOT impedir a sincronização dos demais.

#### Scenario: Login rápido
- **WHEN** o callback de login conclui a sincronização de jogos
- **THEN** a resposta é o redirect para a web sem aguardar as conquistas, que são buscadas em segundo plano

#### Scenario: Um jogo falha
- **WHEN** a Steam responde erro para um jogo da biblioteca
- **THEN** o erro é registrado em log e os demais jogos têm as conquistas gravadas

#### Scenario: Perfil privado
- **WHEN** o usuário não tem jogos gravados porque os detalhes são privados
- **THEN** nenhuma chamada de conquistas é feita e nada é gravado
