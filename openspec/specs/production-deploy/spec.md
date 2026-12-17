# production-deploy Specification

## Purpose
Publica o sistema em produção na VPS em origem única (web, API e login Steam sob o mesmo domínio HTTPS), com deploy automático por push em main e configuração vinda dos secrets do GitHub Actions.

## Requirements

### Requirement: Origem única em produção
O sistema SHALL ser servido em `https://game-tracker.arthurmlopes.systems` por uma única origem: o container web entrega o SPA e encaminha ao backend as rotas da API (`/auth`, `/me`, `/games`, `/friends`, `/stats`, `/integrations`, `/health`). O backend e o Postgres MUST NOT publicar porta no host; só o web escuta, em `127.0.0.1`, atrás do nginx do host que termina o TLS.

#### Scenario: Navegação do navegador numa rota do SPA
- **WHEN** o navegador abre `/games/123` (cabeçalho `Accept: text/html`)
- **THEN** recebe o `index.html` do SPA, e não uma resposta da API

#### Scenario: Chamada de API do SPA
- **WHEN** o SPA chama `GET /games` com `Accept: application/json`
- **THEN** a requisição chega ao backend e o cookie de sessão funciona sem CORS

#### Scenario: Login Steam
- **WHEN** o navegador navega para `/auth/steam/login`
- **THEN** a requisição chega ao backend (nunca ao fallback do SPA) e o `return_to` usa `APP_URL` em HTTPS

#### Scenario: Backend inacessível de fora
- **WHEN** alguém tenta alcançar a porta do backend ou do Postgres pelo IP da VPS
- **THEN** a conexão é recusada

### Requirement: Publicação por push em main
Um push em `main` cujo CI passou SHALL publicar as imagens do backend e do web no GHCR, marcadas com o SHA do commit, e atualizar a stack na VPS para esse SHA. O deploy MUST terminar com sucesso só quando os três serviços estiverem saudáveis (`docker compose up --wait`).

#### Scenario: CI verde em main
- **WHEN** o CI conclui com sucesso para um commit em `main`
- **THEN** as imagens com o SHA são publicadas e a VPS passa a rodar esse SHA

#### Scenario: CI falha ou branch diferente
- **WHEN** o CI falha, ou o commit não é de `main`
- **THEN** nenhum deploy acontece

#### Scenario: Serviço não fica saudável
- **WHEN** o backend não responde em `/health` após o `up`
- **THEN** o job de deploy falha, sem declarar sucesso

### Requirement: Configuração por secrets do Actions
O workflow SHALL montar o `.env` de produção a partir dos secrets do GitHub Actions (`STEAM_API_KEY`, `TOKEN_ENCRYPTION_KEY`, `POSTGRES_PASSWORD`) e de valores não secretos (`APP_URL`, imagens), enviá-lo por stdin no SSH para um arquivo com permissão 600, e MUST NOT passar valores secretos como argumentos de comando nem escrevê-los em log. O deploy MUST falhar antes de tocar a VPS se um valor obrigatório faltar, tiver mais de uma linha, `TOKEN_ENCRYPTION_KEY` não decodificar para 32 bytes, ou `POSTGRES_PASSWORD` contiver `@`, `/`, `#` ou `:`.

#### Scenario: Secret ausente
- **WHEN** `TOKEN_ENCRYPTION_KEY` está vazio no Actions
- **THEN** o deploy falha com o nome do valor faltante, sem conectar na VPS

#### Scenario: Chave de criptografia com tamanho errado
- **WHEN** `TOKEN_ENCRYPTION_KEY` não decodifica para 32 bytes
- **THEN** o deploy falha antes de conectar na VPS

#### Scenario: Valores fora do log e do git
- **WHEN** o deploy roda
- **THEN** nenhum secret aparece no log do job nem em arquivo versionado
