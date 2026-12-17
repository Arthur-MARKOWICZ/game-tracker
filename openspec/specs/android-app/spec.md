# android-app Specification

## Purpose
Aplicativo Android do game-tracker: login Steam, biblioteca de jogos e detalhe com conquistas, usando a mesma API do web.

## Requirements

### Requirement: Login Steam e sessão persistente
O app SHALL autenticar o usuário pelo fluxo Steam OpenID existente (`/auth/steam/login`) numa WebView, MUST reaproveitar o cookie `session` nas chamadas à API e MUST manter a sessão entre aberturas do app até logout ou expiração.

#### Scenario: Primeiro acesso
- **WHEN** o app abre sem sessão válida
- **THEN** mostra a tela de login com o botão "Entrar com Steam"

#### Scenario: Login concluído
- **WHEN** o usuário conclui o login na Steam e o backend responde o callback com o cookie `session`
- **THEN** o app fecha a WebView, confirma a sessão com `GET /me` e abre a biblioteca

#### Scenario: Sessão existente
- **WHEN** o app abre e `GET /me` responde 200
- **THEN** abre direto na biblioteca

#### Scenario: Sessão expirada
- **WHEN** qualquer chamada da API responde 401
- **THEN** o app descarta os cookies e volta à tela de login

#### Scenario: Logout
- **WHEN** o usuário escolhe "Sair"
- **THEN** o app chama `POST /auth/logout`, apaga os cookies locais e volta ao login

### Requirement: Biblioteca de jogos
O app SHALL listar os jogos de `GET /games` com capa, nome, provider, horas jogadas e % de conquistas, e MUST permitir filtrar (100%, jogando agora) e ordenar (nome, horas, conclusão) usando os parâmetros da API.

#### Scenario: Lista com dados
- **WHEN** a API retorna jogos
- **THEN** cada item mostra capa, nome, horas e barra com `completionPercent`, ou "—" quando for nulo

#### Scenario: Filtro e ordenação
- **WHEN** o usuário seleciona o filtro "100%" ou outra ordenação
- **THEN** o app refaz `GET /games` com `filter`/`sort`/`order` correspondentes e atualiza a lista

#### Scenario: Biblioteca vazia
- **WHEN** a API retorna lista vazia
- **THEN** o app informa que ainda não há jogos sincronizados

#### Scenario: Falha de rede
- **WHEN** a chamada falha por rede ou erro 5xx
- **THEN** o app mostra mensagem de erro com ação "Tentar de novo"

### Requirement: Detalhe do jogo com conquistas
Ao tocar num jogo, o app SHALL abrir o detalhe com cabeçalho (capa, nome, horas, progresso) e a lista de `GET /games/{gameId}/achievements` em "Desbloqueadas" e "Bloqueadas", cada item com ícone, nome, descrição e raridade global.

#### Scenario: Jogo com conquistas
- **WHEN** o detalhe carrega com conquistas
- **THEN** mostra as duas seções, com data de desbloqueio quando `unlockedAt` existe, e conquistas bloqueadas atenuadas

#### Scenario: Jogo sem conquistas
- **WHEN** a lista vem vazia ou `completionPercent` é nulo
- **THEN** o cabeçalho mostra "—" e o app informa que o jogo não tem conquistas

#### Scenario: Jogo inexistente
- **WHEN** a API responde 404
- **THEN** o app mostra "Jogo não encontrado" com ação para voltar à biblioteca

### Requirement: Configuração da API em build
O app SHALL ler a URL base da API de uma propriedade de build (`apiUrl`); tráfego HTTP sem TLS MUST ser permitido apenas no build debug.

#### Scenario: Build debug
- **WHEN** o APK debug é gerado sem `apiUrl`
- **THEN** a API aponta para `http://10.0.2.2:8080` (host da máquina vista pelo emulador)

#### Scenario: Build release
- **WHEN** um build release recebe uma `apiUrl` `http://`
- **THEN** o app não consegue abri-la (cleartext bloqueado)
