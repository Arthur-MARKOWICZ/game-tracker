# xbox-connection Specification

## Purpose
Permite ao usuário ligar a própria conta Xbox via API key do OpenXBL, guardada cifrada, para que os dados do Xbox possam ser sincronizados.

## Requirements

### Requirement: Conectar conta Xbox
`PUT /integrations/xbox` SHALL receber `apiKey` (chave OpenXBL do usuário), validá-la junto ao OpenXBL e, se válida, gravar a chave cifrada e o XUID e gamertag do usuário autenticado, substituindo uma conexão anterior. O endpoint MUST exigir sessão.

#### Scenario: Chave válida
- **WHEN** um usuário autenticado envia uma API key aceita pelo OpenXBL
- **THEN** a resposta é 204, a chave fica cifrada em `user_tokens` (provider `xbox`) e XUID e gamertag ficam gravados

#### Scenario: Outra conta Xbox
- **WHEN** o usuário conectado com o XUID `1` conecta uma chave cujo XUID é `2`
- **THEN** os jogos Xbox da conta anterior são removidos; reconectar o mesmo XUID não remove nada

#### Scenario: Chave recusada
- **WHEN** o OpenXBL responde 401/403 à chave
- **THEN** a resposta é 422 com erro `invalid_credentials` e nada é gravado

#### Scenario: Campo ausente
- **WHEN** `apiKey` vem vazio ou o corpo não é JSON válido
- **THEN** a resposta é 400 e nada é gravado

#### Scenario: Sem sessão
- **WHEN** o endpoint é chamado sem sessão válida
- **THEN** a resposta é 401

#### Scenario: OpenXBL indisponível ou chave de cifra ausente
- **WHEN** o OpenXBL não responde (ou responde 429/5xx), ou `TOKEN_ENCRYPTION_KEY` não está configurada
- **THEN** a resposta é 5xx com erro explícito e nada é gravado

#### Scenario: Chave nunca devolvida
- **WHEN** qualquer resposta ou log é produzido nesse fluxo
- **THEN** a API key em texto puro não aparece neles

### Requirement: Desconectar conta Xbox
`DELETE /integrations/xbox` SHALL apagar a chave, o XUID e o gamertag do usuário autenticado, sem apagar jogos já sincronizados.

#### Scenario: Desconexão
- **WHEN** um usuário conectado chama o endpoint
- **THEN** a resposta é 204, chave, XUID e gamertag somem e os jogos Xbox continuam listados

#### Scenario: Já desconectado
- **WHEN** um usuário sem conexão chama o endpoint
- **THEN** a resposta é 204

### Requirement: Perfil mostra a conexão Xbox
`GET /me` SHALL incluir `xboxGamertag` quando o usuário tem conta Xbox conectada, e omiti-lo caso contrário.

#### Scenario: Conectado
- **WHEN** o usuário conectou o Xbox com gamertag `Alice`
- **THEN** `GET /me` traz `xboxGamertag: "Alice"`

#### Scenario: Não conectado
- **WHEN** o usuário nunca conectou o Xbox
- **THEN** `GET /me` não traz o campo
