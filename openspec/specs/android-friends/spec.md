# android-friends Specification

## Purpose
Telas Android de amigos, biblioteca do amigo e comparação de conquistas, usando a mesma API do web.

## Requirements

### Requirement: Amigos e pedidos no app
O app SHALL ter uma tela de amigos acessível da biblioteca, com envio de pedido por SteamID, pedidos recebidos (aceitar, recusar), enviados (cancelar) e lista de amigos (remover), mostrando erro legível para 404, 400 e 409 e o aviso de que o amigo verá jogos, horas e conquistas.

#### Scenario: Enviar pedido
- **WHEN** o usuário envia um SteamID válido
- **THEN** o pedido aparece em enviados

#### Scenario: Pedido duplicado
- **WHEN** a API responde 409 ao envio
- **THEN** o app mostra que já existe pedido ou amizade com esse usuário

#### Scenario: Aceitar
- **WHEN** o usuário aceita um pedido recebido
- **THEN** o amigo passa para a lista de amigos

### Requirement: Biblioteca e comparação no app
Ao abrir um amigo, o app SHALL mostrar os jogos dele e os jogos em comum; ao abrir um jogo em comum, SHALL mostrar as conquistas com o estado de cada lado e as contagens. 404 MUST mostrar "não encontrado" com volta para a lista de amigos; sessão expirada (401) MUST levar ao login como nas demais telas.

#### Scenario: Jogos em comum
- **WHEN** o usuário abre um amigo com jogos em comum
- **THEN** a lista de jogos em comum mostra horas e % de cada lado

#### Scenario: Comparação
- **WHEN** o usuário abre um jogo em comum
- **THEN** cada conquista mostra desbloqueada ou bloqueada para o usuário e para o amigo

#### Scenario: Sessão expirada
- **WHEN** a API responde 401 em qualquer tela de amigos
- **THEN** o app volta à tela de login
