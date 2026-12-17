# Spec Delta

## ADDED Requirements

### Requirement: Retorno do login a uma origem permitida
`GET /auth/steam/login` SHALL aceitar o parâmetro opcional `return` com uma origem; quando ela consta em `CORS_ORIGINS`, o callback bem-sucedido MUST redirecionar para `<origem>/` em vez de `APP_URL`. Origem fora da lista MUST ser rejeitada com 400 antes de qualquer redirecionamento.

#### Scenario: Retorno permitido
- **WHEN** o login é iniciado com `?return=tauri://localhost` presente em `CORS_ORIGINS` e o callback conclui com sucesso
- **THEN** o 302 do callback aponta para `tauri://localhost/`

#### Scenario: Retorno não permitido
- **WHEN** o login é iniciado com `?return=https://evil.example` fora da lista
- **THEN** a resposta é 400 no formato de erro do contrato e não há redirecionamento para a Steam

#### Scenario: Sem parâmetro
- **WHEN** o login é iniciado sem `return`
- **THEN** o callback redireciona para `APP_URL` como antes

## MODIFIED Requirements

### Requirement: Sessão por cookie
Após um login válido o sistema SHALL definir o cookie `session` como HttpOnly, com validade limitada, e redirecionar para a web. O cookie MUST ser `SameSite=Lax`, exceto quando `CORS_ORIGINS` está definida e `APP_URL` é HTTPS: nesse caso MUST ser `SameSite=None; Secure`. O valor do cookie MUST ser imprevisível e MUST NOT ser guardado em texto claro no banco.

#### Scenario: Cookie definido
- **WHEN** o callback conclui com sucesso sem `CORS_ORIGINS`
- **THEN** a resposta é um 302 para a web com `Set-Cookie: session=...; HttpOnly; SameSite=Lax`

#### Scenario: Cookie cross-site
- **WHEN** o callback conclui com sucesso, `CORS_ORIGINS` está definida e `APP_URL` começa com `https://`
- **THEN** o `Set-Cookie` traz `HttpOnly; Secure; SameSite=None`

#### Scenario: Sessão expirada
- **WHEN** uma requisição traz um cookie de sessão já vencido
- **THEN** ela é tratada como sem sessão e responde 401
