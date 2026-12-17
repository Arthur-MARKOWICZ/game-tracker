# web-friends Specification

## Purpose
Telas web para gerenciar amigos, ver a biblioteca de um amigo e comparar conquistas de um jogo em comum.

## Requirements

### Requirement: Tela de amigos
A rota `/friends` SHALL exigir sessão (redirecionando ao login sem ela) e mostrar: campo para enviar pedido por SteamID, pedidos recebidos com Aceitar e Recusar, pedidos enviados com Cancelar e a lista de amigos com Remover. Erros 404, 400 e 409 do envio MUST aparecer como mensagem legível junto ao campo. Antes de enviar, a tela MUST avisar que o amigo passará a ver jogos, horas e conquistas.

#### Scenario: Enviar pedido
- **WHEN** o usuário digita um SteamID válido e envia
- **THEN** o pedido aparece em enviados e o campo é limpo

#### Scenario: SteamID inexistente
- **WHEN** a API responde 404 ao envio
- **THEN** a tela mostra que o usuário não foi encontrado e não altera as listas

#### Scenario: Aceitar pedido
- **WHEN** o usuário clica em Aceitar num pedido recebido
- **THEN** o pedido sai de recebidos e o novo amigo aparece na lista

#### Scenario: Sem amigos
- **WHEN** a lista de amigos está vazia
- **THEN** a tela mostra um estado vazio explicando como adicionar alguém

### Requirement: Biblioteca e jogos em comum do amigo
A rota `/friends/:userId` SHALL mostrar os jogos do amigo (horas e % de conquistas) e, em destaque, os jogos em comum, cada um levando à comparação. Amigo inexistente ou removido (404) MUST mostrar estado de "não encontrado" com link para `/friends`.

#### Scenario: Jogos em comum
- **WHEN** o usuário abre o perfil de um amigo com 2 jogos em comum
- **THEN** a seção de jogos em comum lista os 2 com horas e % de cada lado

#### Scenario: Amigo removido
- **WHEN** a API responde 404 ao abrir `/friends/:userId`
- **THEN** a tela mostra "não encontrado" com link para `/friends`

### Requirement: Comparação de conquistas
A rota `/friends/:userId/games/:gameId` SHALL listar as conquistas do jogo com o estado de cada lado (desbloqueada com data, ou bloqueada), na ordem da API, com contagem de desbloqueadas de cada lado no topo. O estado MUST ser comunicado por texto ou ícone além da cor.

#### Scenario: Estados distintos
- **WHEN** uma conquista foi desbloqueada só pelo usuário
- **THEN** a linha mostra "desbloqueada" no lado do usuário e "bloqueada" no do amigo

#### Scenario: Contagem
- **WHEN** o usuário tem 5 e o amigo 3 conquistas desbloqueadas
- **THEN** o topo mostra 5 e 3 respectivamente

#### Scenario: Carregamento e erro
- **WHEN** a requisição está em andamento ou falha
- **THEN** a tela mostra indicador de carregamento ou mensagem de erro com opção de tentar de novo

### Requirement: Navegação para amigos
A barra lateral SHALL ter um link para `/friends`.

#### Scenario: Link na barra lateral
- **WHEN** o usuário logado vê qualquer tela com a barra lateral
- **THEN** existe o item "Amigos" que abre `/friends`
