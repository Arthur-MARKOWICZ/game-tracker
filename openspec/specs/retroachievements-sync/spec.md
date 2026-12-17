# retroachievements-sync Specification

## Purpose
Mantém no banco os jogos e conquistas RetroAchievements de cada usuário conectado, na mesma forma dos dados da Steam, para que a biblioteca mostre as duas plataformas juntas.

## Requirements

### Requirement: Gravação dos jogos RetroAchievements
A sincronização SHALL gravar em `games` um registro por jogo da conta RA do usuário, com nome, imagem e `provider = retroachievements`, identificado pelo id do jogo no RA, sem duplicar em sincronizações repetidas.

#### Scenario: Primeira sincronização
- **WHEN** um usuário conectado com 3 jogos no RA é sincronizado
- **THEN** existem 3 linhas em `games` com provider `retroachievements`, ao lado dos jogos Steam do mesmo usuário

#### Scenario: Sincronização repetida
- **WHEN** o mesmo usuário é sincronizado de novo
- **THEN** não surgem linhas duplicadas

#### Scenario: Biblioteca longa
- **WHEN** o RA devolve os jogos em mais de uma página
- **THEN** todas as páginas são lidas e gravadas

### Requirement: Sem tempo jogado no RetroAchievements
Como o RA não informa tempo jogado, jogos RA SHALL ser gravados com 0 minutos totais e recentes, e a sincronização MUST NOT gravar snapshots de tempo para eles.

#### Scenario: Jogo RA na lista
- **WHEN** `GET /games` lista um jogo RA
- **THEN** `hoursPlayed` é 0 e `playingNow` é falso

#### Scenario: Sem snapshots
- **WHEN** jogos RA são sincronizados
- **THEN** nenhum snapshot de tempo é criado para eles

### Requirement: Conquistas, raridade e % de 100% do RA
A sincronização SHALL gravar as conquistas de cada jogo RA com nome, descrição, ícone, estado e data de desbloqueio, e raridade igual ao percentual de jogadores distintos que a desbloquearam. `achievementsUnlocked`, `achievementsTotal` e `completionPercent` do jogo MUST ser atualizados como na Steam.

#### Scenario: Jogo parcialmente concluído
- **WHEN** um jogo RA tem 10 conquistas e o usuário desbloqueou 5
- **THEN** o jogo guarda 5/10 e `completionPercent` 50

#### Scenario: Raridade
- **WHEN** uma conquista foi desbloqueada por 25 de 100 jogadores distintos
- **THEN** sua raridade é 25

#### Scenario: Jogo sem conquistas
- **WHEN** um jogo RA não tem conquistas
- **THEN** `completionPercent` é nulo e `achievementsTotal` é 0

#### Scenario: Falha em um jogo
- **WHEN** a busca de conquistas de um jogo falha
- **THEN** os demais jogos continuam sendo sincronizados

### Requirement: Sincronização ao conectar e periódica
O backend SHALL sincronizar o RA do usuário logo após a conexão (jogos antes da resposta, conquistas em segundo plano) e a cada ciclo do job periódico, sem que uma falha do RA impeça a sincronização Steam do mesmo usuário, nem o inverso.

#### Scenario: Após conectar
- **WHEN** a conexão é aceita
- **THEN** os jogos RA do usuário estão gravados quando a resposta 204 é devolvida

#### Scenario: Ciclo periódico
- **WHEN** o job roda com um usuário conectado ao RA
- **THEN** jogos e conquistas RA dele são atualizados

#### Scenario: Usuário sem RA
- **WHEN** o job roda para um usuário sem conta RA conectada
- **THEN** nenhuma chamada ao RA é feita para ele

#### Scenario: RA fora do ar
- **WHEN** o RA responde erro HTTP para um usuário
- **THEN** o erro vai para o log, os dados RA existentes ficam intactos e a sincronização Steam do usuário não é afetada
