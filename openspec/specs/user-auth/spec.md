# user-auth Specification

## Purpose
Permite que um usuário entre no sistema com a conta Steam, mantenha uma sessão autenticada e saia, guardando seu cadastro e SteamID para o restante da API.

## Requirements

### Requirement: Início do login Steam
`GET /auth/steam/login` SHALL redirecionar o navegador para a página de login OpenID da Steam, indicando o callback do sistema como retorno.

#### Scenario: Redirecionamento para a Steam
- **WHEN** um visitante acessa `/auth/steam/login`
- **THEN** a resposta é um 302 para `steamcommunity.com/openid/login` cujo retorno aponta para `/auth/steam/callback`

#### Scenario: Servidor sem chave da Steam
- **WHEN** `STEAM_API_KEY` não está configurada e alguém acessa `/auth/steam/login`
- **THEN** a resposta é 500 no formato de erro do contrato

### Requirement: Validação da asserção da Steam
`GET /auth/steam/callback` MUST aceitar o login apenas quando a Steam confirma a asserção e o retorno é este callback; qualquer outro caso SHALL responder 400 sem criar sessão.

#### Scenario: Asserção válida
- **WHEN** o callback recebe parâmetros `openid.*` que a Steam confirma como válidos
- **THEN** o usuário é identificado pelo SteamID e a sessão é criada

#### Scenario: Asserção forjada ou rejeitada
- **WHEN** a Steam não confirma os parâmetros, ou o usuário cancelou o login
- **THEN** a resposta é 400 no formato de erro do contrato e nenhum cookie de sessão é definido

#### Scenario: Retorno para outro endereço
- **WHEN** o parâmetro `openid.return_to` não é o callback deste sistema
- **THEN** a resposta é 400 e nenhum cookie de sessão é definido

### Requirement: Cadastro no primeiro login
O sistema SHALL manter um usuário por SteamID, criado no primeiro login e com nome, avatar e `gameDetailsPublic` atualizados a cada login.

#### Scenario: Primeiro login
- **WHEN** um SteamID ainda não cadastrado conclui o login
- **THEN** um usuário é criado com o SteamID, nome e avatar da Steam, e `GET /me` o devolve

#### Scenario: Login repetido
- **WHEN** o mesmo SteamID entra novamente
- **THEN** nenhum usuário novo é criado e o nome, o avatar e `gameDetailsPublic` refletem o perfil atual da Steam

### Requirement: Sessão por cookie
Após um login válido o sistema SHALL definir o cookie `session` como HttpOnly e SameSite=Lax, com validade limitada, e redirecionar para a web. O valor do cookie MUST ser imprevisível e MUST NOT ser guardado em texto claro no banco.

#### Scenario: Cookie definido
- **WHEN** o callback conclui com sucesso
- **THEN** a resposta é um 302 para a web com `Set-Cookie: session=...; HttpOnly; SameSite=Lax`

#### Scenario: Sessão expirada
- **WHEN** uma requisição traz um cookie de sessão já vencido
- **THEN** ela é tratada como sem sessão e responde 401

### Requirement: Perfil do usuário autenticado
`GET /me` SHALL devolver o `User` do contrato do dono da sessão, incluindo `steamId` e `gameDetailsPublic`; sem sessão válida MUST responder 401.

#### Scenario: Usuário autenticado
- **WHEN** `GET /me` é chamado com uma sessão válida
- **THEN** a resposta é 200 com o `steamId` salvo no primeiro login

#### Scenario: Sem sessão
- **WHEN** `GET /me` é chamado sem cookie ou com cookie desconhecido
- **THEN** a resposta é 401 no formato de erro do contrato

### Requirement: Aviso de perfil com detalhes privados
O sistema SHALL definir `gameDetailsPublic` como falso quando a Steam não expõe a lista de jogos do usuário, para que os clientes mostrem o aviso.

#### Scenario: Detalhes do jogo privados
- **WHEN** um usuário com "Detalhes do jogo" privado faz login
- **THEN** `GET /me` devolve `gameDetailsPublic` falso

#### Scenario: Detalhes do jogo públicos
- **WHEN** um usuário com "Detalhes do jogo" públicos faz login
- **THEN** `GET /me` devolve `gameDetailsPublic` verdadeiro

### Requirement: Logout
`POST /auth/logout` SHALL encerrar a sessão atual de modo que o mesmo cookie deixe de ser aceito, e responder 204.

#### Scenario: Logout com sessão
- **WHEN** `POST /auth/logout` é chamado com uma sessão válida
- **THEN** a resposta é 204, o cookie é limpo e um `GET /me` com o cookie antigo responde 401

#### Scenario: Logout sem sessão
- **WHEN** `POST /auth/logout` é chamado sem sessão válida
- **THEN** a resposta é 401
