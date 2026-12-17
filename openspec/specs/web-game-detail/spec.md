# web-game-detail Specification

## Purpose
Define a tela de detalhe de um jogo no web: progresso de conquistas e lista de conquistas desbloqueadas e bloqueadas com raridade global.

## Requirements

### Requirement: Acesso e identificação do jogo
O web SHALL exibir o detalhe em `/games/:gameId` apenas para usuário autenticado, MUST levar o visitante sem sessão ao login e MUST informar quando o jogo não existe.

#### Scenario: Sessão expirada
- **WHEN** a API responde 401 ao carregar o detalhe
- **THEN** o web mostra a tela de login

#### Scenario: Jogo inexistente
- **WHEN** o `gameId` da rota não corresponde a nenhum jogo do usuário
- **THEN** o web mostra "Jogo não encontrado" com link para a biblioteca

### Requirement: Cabeçalho com progresso
O detalhe SHALL mostrar capa, nome, horas jogadas, barra de progresso e % de conquistas do jogo, no mesmo formato da biblioteca.

#### Scenario: Jogo com conquistas
- **WHEN** o jogo tem `completionPercent` informado
- **THEN** o cabeçalho mostra a barra, o percentual e "desbloqueadas de total"

#### Scenario: Jogo sem conquistas
- **WHEN** o jogo tem `completionPercent` nulo ou a lista de conquistas vem vazia
- **THEN** o cabeçalho mostra "—" no lugar do percentual e a página informa que o jogo não tem conquistas

### Requirement: Lista de conquistas
O detalhe SHALL listar as conquistas em duas seções, "Desbloqueadas" e "Bloqueadas", cada item com ícone, nome, descrição e raridade global em percentual.

#### Scenario: Conquista desbloqueada
- **WHEN** uma conquista tem `unlocked` verdadeiro
- **THEN** ela aparece em "Desbloqueadas" com a data de desbloqueio quando `unlockedAt` existe

#### Scenario: Conquista bloqueada
- **WHEN** uma conquista tem `unlocked` falso
- **THEN** ela aparece em "Bloqueadas" com aparência atenuada

#### Scenario: Conquista oculta sem descrição
- **WHEN** uma conquista bloqueada é `hidden` e não tem `description`
- **THEN** o item mostra "Conquista oculta" no lugar da descrição

#### Scenario: Raridade ausente
- **WHEN** uma conquista não tem `rarityPercent`
- **THEN** o item não mostra raridade

#### Scenario: Seção vazia
- **WHEN** uma das seções não tem conquistas
- **THEN** a seção não é exibida

### Requirement: Carregamento e erro
O detalhe SHALL indicar o carregamento e, em falha da API, mostrar mensagem de erro com ação de tentar de novo.

#### Scenario: Falha ao carregar conquistas
- **WHEN** a requisição de conquistas falha com erro diferente de 401 e 404
- **THEN** o web mostra a mensagem de erro e o botão "Tentar de novo", que refaz a requisição
