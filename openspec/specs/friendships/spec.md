# friendships Specification

## Purpose
Permite que usuários do game-tracker se tornem amigos por pedido e aceite, para que só amigos aceitos vejam os dados uns dos outros.

## Requirements

### Requirement: Enviar pedido de amizade
`POST /friends/requests` com `{ "steamId": "<id>" }` SHALL criar um pedido pendente do usuário da sessão para o usuário com esse SteamID e responder 201. SteamID sem conta MUST responder 404, o próprio SteamID MUST responder 400, e pedido já pendente ou amizade já aceita MUST responder 409, todos no formato de erro do contrato. Sem sessão MUST responder 401.

#### Scenario: Pedido criado
- **WHEN** A envia `POST /friends/requests` com o SteamID de B, que tem conta
- **THEN** a resposta é 201 e o pedido aparece em `outgoing` de A e em `incoming` de B

#### Scenario: SteamID desconhecido
- **WHEN** A envia pedido para um SteamID sem conta
- **THEN** a resposta é 404

#### Scenario: Pedido a si mesmo
- **WHEN** A envia pedido com o próprio SteamID
- **THEN** a resposta é 400

#### Scenario: Pedido repetido ou já amigos
- **WHEN** A envia pedido para B que já tem pedido pendente de A, ou já é amigo de A
- **THEN** a resposta é 409

#### Scenario: Pedido cruzado
- **WHEN** A tem pedido pendente para B e B envia pedido para A
- **THEN** a resposta é 201 e A e B ficam amigos sem passo adicional

### Requirement: Aceitar pedido
`POST /friends/requests/{userId}/accept` SHALL transformar em amizade o pedido pendente enviado por `{userId}` ao usuário da sessão e responder 204. Sem pedido pendente desse usuário para o usuário da sessão MUST responder 404; quem enviou o pedido não pode aceitá-lo.

#### Scenario: Aceite pelo destinatário
- **WHEN** B aceita o pedido pendente de A
- **THEN** a resposta é 204 e A e B aparecem na lista de amigos um do outro

#### Scenario: Aceite pelo remetente
- **WHEN** A tenta aceitar o pedido que ela mesma enviou a B
- **THEN** a resposta é 404 e o pedido continua pendente

### Requirement: Recusar, cancelar e desfazer
`DELETE /friends/{userId}` SHALL remover a relação entre o usuário da sessão e `{userId}` em qualquer sentido e status (recusar pedido recebido, cancelar enviado ou desfazer amizade) e responder 204. Sem relação MUST responder 404. Após desfazer, nenhum dos dois MUST ver dados do outro.

#### Scenario: Desfazer amizade
- **WHEN** A chama `DELETE /friends/{B}` sendo amiga de B
- **THEN** a resposta é 204 e B some da lista de amigos de A e A da de B

#### Scenario: Recusar pedido
- **WHEN** B chama `DELETE /friends/{A}` com pedido pendente de A
- **THEN** a resposta é 204 e o pedido some de `incoming` de B

#### Scenario: Sem relação
- **WHEN** A chama `DELETE /friends/{C}` sem relação alguma com C
- **THEN** a resposta é 404

### Requirement: Listar amigos e pedidos
`GET /friends` SHALL devolver os amigos aceitos do usuário da sessão como array de `Friend` (`id`, `displayName`, `avatarUrl` se houver), ordenado por `displayName`; sem amigos devolve `[]`. `GET /friends/requests` SHALL devolver `{ "incoming": [...], "outgoing": [...] }` com pedidos pendentes no mesmo formato. Os itens MUST NOT conter tokens, XUID ou usernames de integrações.

#### Scenario: Lista de amigos
- **WHEN** A, amiga de B e C, chama `GET /friends`
- **THEN** a resposta é 200 com B e C ordenados por nome e nenhum outro usuário

#### Scenario: Pedidos pendentes
- **WHEN** A tem um pedido recebido de B e um enviado a C
- **THEN** `GET /friends/requests` devolve B em `incoming` e C em `outgoing`

#### Scenario: Sem sessão
- **WHEN** qualquer rota de amigos é chamada sem sessão válida
- **THEN** a resposta é 401
