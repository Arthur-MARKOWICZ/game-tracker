# steam-games-sync Specification

## Purpose
Mantém no banco os jogos de cada usuário Steam e o tempo jogado, para que a API e as próximas funcionalidades leiam dados locais em vez de chamar a Steam a cada requisição.

## Requirements

### Requirement: Gravação da biblioteca Steam
A sincronização SHALL gravar em `games` um registro por jogo da biblioteca do usuário, com nome, imagem, total de minutos jogados e minutos jogados nas últimas duas semanas, identificado por usuário, plataforma `steam` e appid.

#### Scenario: Primeira sincronização
- **WHEN** um usuário com perfil público e 3 jogos é sincronizado pela primeira vez
- **THEN** existem 3 linhas em `games` para ele, com nome e minutos totais da Steam

#### Scenario: Jogado recentemente
- **WHEN** a Steam informa 120 minutos nas últimas duas semanas para um jogo
- **THEN** a linha desse jogo guarda 120 em minutos recentes, e os jogos ausentes de `GetRecentlyPlayedGames` guardam 0

#### Scenario: Sincronização repetida
- **WHEN** o mesmo usuário é sincronizado de novo e um jogo passou de 60 para 90 minutos
- **THEN** não surgem linhas duplicadas e a linha existente passa a ter 90 minutos

### Requirement: Perfil sem detalhes de jogo públicos
A sincronização MUST NOT gravar nem apagar jogos nem falhar quando a Steam não expõe a biblioteca do usuário.

#### Scenario: Perfil privado
- **WHEN** `GetOwnedGames` volta sem a chave `games`
- **THEN** a sincronização termina sem erro e `games` fica como estava

#### Scenario: Jogo sem tempo registrado
- **WHEN** um jogo da biblioteca tem 0 minutos jogados
- **THEN** ele é gravado com 0 minutos

### Requirement: Sincronização após o login
O callback de login SHALL sincronizar os jogos do usuário depois de criar a sessão, e uma falha na sincronização MUST NOT impedir o login.

#### Scenario: Login com sucesso
- **WHEN** o callback valida a asserção e a Steam responde normalmente
- **THEN** a sessão é criada, os jogos são gravados e a resposta é o redirect para a web

#### Scenario: Steam falha na sincronização
- **WHEN** `GetOwnedGames` responde erro HTTP durante o login
- **THEN** a sessão é criada, o redirect acontece e o erro é apenas registrado em log
