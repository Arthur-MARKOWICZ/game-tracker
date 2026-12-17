# playtime-snapshots Specification

## Purpose
Guarda a evolução do tempo jogado por jogo, já que a Steam só informa o total atual.

## Requirements

### Requirement: Snapshot de tempo por sincronização
Cada sincronização de jogos SHALL gravar, para cada jogo sincronizado, um snapshot com o total de minutos jogados e o instante da captura, mantendo os snapshots anteriores.

#### Scenario: Duas execuções
- **WHEN** um jogo é sincronizado duas vezes, com 60 e depois 90 minutos
- **THEN** existem 2 snapshots do jogo (60 e 90), em ordem cronológica

#### Scenario: Tempo inalterado
- **WHEN** o jogo é sincronizado de novo sem mudança de tempo
- **THEN** um novo snapshot com o mesmo valor é gravado

#### Scenario: Sincronização no login
- **WHEN** o usuário faz login e os jogos são sincronizados
- **THEN** os snapshots são gravados como em qualquer outra sincronização

### Requirement: Snapshots acompanham o jogo
Os snapshots MUST ser removidos junto com o jogo ou o usuário a que pertencem, e MUST NOT ser gravados quando a sincronização não grava jogos.

#### Scenario: Perfil privado
- **WHEN** a sincronização termina sem jogos porque os detalhes são privados
- **THEN** nenhum snapshot é gravado

#### Scenario: Remoção do usuário
- **WHEN** um usuário é removido
- **THEN** seus snapshots deixam de existir
