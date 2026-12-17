# xbox-sync Specification

## Purpose
Sincroniza jogos e conquistas do Xbox (via OpenXBL) para a biblioteca unificada, respeitando o limite de requisições do OpenXBL.

## Requirements

### Requirement: Sincronizar jogos Xbox
O sistema SHALL gravar em `games` com `provider = xbox` os títulos da conta Xbox conectada, ao conectar e em cada rodada do job periódico, com 0 minutos jogados e sem criar snapshot de tempo.

#### Scenario: Primeira sincronização
- **WHEN** um usuário conecta a conta Xbox
- **THEN** seus títulos aparecem em `GET /games` com `provider: "xbox"` e `hours` 0

#### Scenario: Job periódico
- **WHEN** a rodada do job processa um usuário com Xbox conectado
- **THEN** os jogos Xbox são atualizados, e a falha do Xbox não impede o sync da Steam nem do RA, nem apaga dados

#### Scenario: Sem snapshot
- **WHEN** jogos Xbox são gravados
- **THEN** nenhum snapshot de tempo é criado para eles

### Requirement: Sincronizar conquistas Xbox
O sistema SHALL gravar as conquistas de cada título Xbox com nome, descrição, ícone, data de desbloqueio e raridade, de modo que o % de 100% seja calculado como na Steam.

#### Scenario: Conquistas com progresso
- **WHEN** um título tem 10 conquistas e 4 desbloqueadas
- **THEN** o jogo mostra 4 de 10 e as desbloqueadas trazem a data

#### Scenario: Título sem conquistas
- **WHEN** o OpenXBL devolve lista vazia para o título
- **THEN** o jogo fica sem conquistas e a sincronização continua

#### Scenario: Conquistas paginadas
- **WHEN** a resposta traz continuation token
- **THEN** as páginas seguintes são lidas até acabar

### Requirement: Respeitar o limite do OpenXBL
Ao receber 429, o sistema SHALL interromper a rodada Xbox daquele usuário sem apagar dados já gravados; os títulos restantes são tentados na próxima rodada.

#### Scenario: Limite estourado
- **WHEN** o OpenXBL responde 429 no meio das conquistas
- **THEN** nenhuma outra requisição Xbox é feita na rodada, o que já foi gravado permanece e o erro é logado sem a chave
