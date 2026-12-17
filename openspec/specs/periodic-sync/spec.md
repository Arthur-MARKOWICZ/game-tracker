# periodic-sync Specification

## Purpose
Mantém jogos, tempo e conquistas de todos os usuários Steam atualizados sem depender do login.

## Requirements

### Requirement: Sincronização periódica de todos os usuários
O backend SHALL sincronizar jogos, tempo e conquistas de cada usuário cadastrado a cada intervalo configurável por `SYNC_INTERVAL` (padrão 6 horas), com a primeira execução ao subir.

#### Scenario: Ciclo normal
- **WHEN** o intervalo configurado passa com 2 usuários cadastrados
- **THEN** os jogos e as conquistas dos dois são atualizados e cada jogo ganha um novo snapshot

#### Scenario: Intervalo configurado
- **WHEN** `SYNC_INTERVAL=1h` está definido
- **THEN** o ciclo seguinte começa 1 hora depois do fim do anterior

#### Scenario: Desligado ou sem chave
- **WHEN** `SYNC_INTERVAL=0` ou `STEAM_API_KEY` está vazia
- **THEN** nenhum ciclo é executado e o backend sobe normalmente

#### Scenario: Valor inválido
- **WHEN** `SYNC_INTERVAL` não é uma duração válida, é negativa ou é menor que 1 minuto (exceto `0`)
- **THEN** o backend recusa subir com erro de configuração

### Requirement: Respeito ao limite da API Steam
Os usuários SHALL ser sincronizados um por vez, e um novo ciclo MUST NOT começar enquanto o anterior não terminou.

#### Scenario: Ciclo mais longo que o intervalo
- **WHEN** um ciclo dura mais que `SYNC_INTERVAL`
- **THEN** o próximo ciclo só começa depois que ele termina, sem execuções concorrentes

### Requirement: Tolerância a falhas por usuário
A falha na sincronização de um usuário MUST NOT impedir a dos demais nem derrubar o job.

#### Scenario: Um usuário falha
- **WHEN** a Steam responde erro HTTP para o primeiro de 2 usuários
- **THEN** o erro é registrado em log e o segundo usuário é sincronizado normalmente

#### Scenario: Perfil privado
- **WHEN** um usuário tem os detalhes de jogo privados
- **THEN** ele é pulado sem erro, sem apagar seus dados e sem criar snapshots
