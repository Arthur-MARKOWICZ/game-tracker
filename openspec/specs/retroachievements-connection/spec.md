# retroachievements-connection Specification

## Purpose
Permite ao usuário ligar a própria conta RetroAchievements ao sistema, guardando a API key cifrada, para que os dados do RA possam ser sincronizados.

## Requirements

### Requirement: Conectar conta RetroAchievements
`PUT /integrations/retroachievements` SHALL receber `username` e `apiKey`, validá-los junto ao RA e, se válidos, gravar a chave cifrada e o username do usuário autenticado, substituindo uma conexão anterior. O endpoint MUST exigir sessão.

#### Scenario: Credenciais válidas
- **WHEN** um usuário autenticado envia username e API key aceitos pelo RA
- **THEN** a resposta é 204, a chave fica cifrada em `user_tokens` (provider `retroachievements`) e o username fica gravado

#### Scenario: Outra conta RA
- **WHEN** o usuário já conectado como `alice` conecta como `bob`
- **THEN** os jogos RA de `alice` são removidos; reconectar a mesma conta não remove nada

#### Scenario: Credenciais recusadas
- **WHEN** o RA recusa o par username/API key
- **THEN** a resposta é 422 com erro `invalid_credentials` e nada é gravado

#### Scenario: Campo ausente
- **WHEN** `username` ou `apiKey` vem vazio ou o corpo não é JSON válido
- **THEN** a resposta é 400 e nada é gravado

#### Scenario: Sem sessão
- **WHEN** o endpoint é chamado sem sessão válida
- **THEN** a resposta é 401

#### Scenario: RA indisponível ou chave de cifra ausente
- **WHEN** o RA não responde, ou `TOKEN_ENCRYPTION_KEY` não está configurada
- **THEN** a resposta é 5xx com erro explícito e nada é gravado

#### Scenario: Chave nunca devolvida
- **WHEN** qualquer resposta ou log é produzido nesse fluxo
- **THEN** a API key em texto puro não aparece neles

### Requirement: Desconectar conta RetroAchievements
`DELETE /integrations/retroachievements` SHALL apagar a chave e o username do usuário autenticado, sem apagar jogos já sincronizados.

#### Scenario: Desconexão
- **WHEN** um usuário conectado chama o endpoint
- **THEN** a resposta é 204, a chave e o username somem e os jogos RA continuam listados

#### Scenario: Já desconectado
- **WHEN** um usuário sem conexão chama o endpoint
- **THEN** a resposta é 204

### Requirement: Perfil mostra a conexão
`GET /me` SHALL incluir `retroachievementsUsername` quando o usuário tem conta RA conectada, e omiti-lo caso contrário.

#### Scenario: Conectado
- **WHEN** o usuário conectou o RA com username `alice`
- **THEN** `GET /me` traz `retroachievementsUsername: "alice"`

#### Scenario: Não conectado
- **WHEN** o usuário nunca conectou o RA
- **THEN** `GET /me` não traz o campo
