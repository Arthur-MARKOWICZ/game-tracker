# Spec Delta

## Purpose

Permite que clientes servidos de outras origens (como o app desktop) chamem a API com a sessão do usuário, sem abrir a API para origens não confiáveis.

## ADDED Requirements

### Requirement: CORS por lista de origens
O backend SHALL ler `CORS_ORIGINS` (lista separada por vírgulas) e, para requisições cujo `Origin` está na lista, responder com `Access-Control-Allow-Origin` igual a esse `Origin` e `Access-Control-Allow-Credentials: true`. Com a lista vazia nenhum cabeçalho CORS é enviado.

#### Scenario: Origem permitida
- **WHEN** uma requisição `GET /me` chega com `Origin` presente em `CORS_ORIGINS`
- **THEN** a resposta traz `Access-Control-Allow-Origin` com essa origem e `Access-Control-Allow-Credentials: true`

#### Scenario: Origem desconhecida
- **WHEN** uma requisição chega com `Origin` fora da lista
- **THEN** a resposta não traz cabeçalhos `Access-Control-*`

#### Scenario: Lista vazia
- **WHEN** `CORS_ORIGINS` não está definida
- **THEN** nenhuma resposta traz cabeçalhos `Access-Control-*`

### Requirement: Preflight
Para `OPTIONS` vindo de origem permitida, o backend SHALL responder 204 com os métodos (`GET, POST, OPTIONS`) e cabeçalhos (`Content-Type`) permitidos, sem exigir sessão.

#### Scenario: Preflight permitido
- **WHEN** chega `OPTIONS /auth/logout` com `Origin` permitido e `Access-Control-Request-Method: POST`
- **THEN** a resposta é 204 com `Access-Control-Allow-Methods` incluindo `POST`

#### Scenario: Preflight de origem desconhecida
- **WHEN** chega `OPTIONS` com `Origin` fora da lista
- **THEN** a resposta não autoriza a requisição (sem `Access-Control-Allow-Origin`)
