# Proposal

## Why

O web já cobre login, biblioteca, detalhe e dashboard (issues 10–12), mas só roda no navegador. A issue 13 pede um app desktop (Linux/Windows) que embrulhe o build de `web/` em Tauri, sem lógica nativa além do necessário. Decisão tomada: o desktop fala com um backend remoto em HTTPS, então o front deixa de ser same-origin com a API e o login por cookie precisa funcionar entre origens.

## What Changes

- Novo projeto Tauri em `desktop/` que usa o build de `web/` (`frontendDist`), com janela, ícone e bundles de instalador para Linux e Windows.
- `web/`: URL base da API configurável em build (`VITE_API_URL`); vazia mantém o comportamento atual (mesma origem, proxy do Vite). O link de login passa a apontar para a API e informa a origem de retorno.
- Backend: CORS com credenciais para uma lista de origens permitidas (`CORS_ORIGINS`, vazia = desligado, comportamento atual).
- Backend: quando `CORS_ORIGINS` está definida e o app é HTTPS, o cookie `session` sai com `SameSite=None; Secure`; `GET /auth/steam/login` aceita `?return=<origem>` (só origens permitidas) e o callback redireciona para ela em vez de `APP_URL`.
- `docs/openapi.yaml` atualizado antes do código (parâmetro `return`, nota sobre cookie/CSRF do logout).
- `make desktop-build` / `make desktop-dev`; `env.example` documenta `CORS_ORIGINS`.

## Capabilities

### New Capabilities
- `desktop-app`: aplicativo desktop Tauri que empacota o web, abre, faz login e lista os jogos usando a API remota.
- `cross-origin-access`: o backend aceita chamadas com credenciais apenas de origens explicitamente permitidas.

### Modified Capabilities
- `user-auth`: o cookie de sessão pode ser `SameSite=None; Secure` quando há origens cross-origin permitidas, e o login pode retornar a uma origem permitida.

## Impact

- Código: `desktop/` (novo), `web/src/api/client.ts`, `web/src/pages/LoginPage.tsx`, `backend/cmd/server/{config,auth,main}.go`, `docs/openapi.yaml`, `Makefile`, `env.example`.
- Dependências: Rust/Tauri 2 (+ `@tauri-apps/cli` em `desktop/`); nenhuma nova no backend (CORS à mão, poucas linhas).
- Segurança: com `SameSite=None` o logout deixa de ser protegido por SameSite contra CSRF (impacto baixo, ver design).
- Fora de escopo: macOS, auto-update, assinatura de código, login via navegador do sistema, mobile.
