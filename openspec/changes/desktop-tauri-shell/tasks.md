# Tasks

## 1. Spike de viabilidade (Linux)

- [x] 1.1 Criar `desktop/` com Tauri 2 mínimo (`tauri.conf.json`, ícone, `@tauri-apps/cli`) carregando `web/dist`; verificar com `make desktop-dev` que a janela abre e mostra o login.
- [ ] 1.2 Validar com um backend HTTPS (túnel ou staging) que o cookie `SameSite=None` é aceito e reenviado pelo webview Linux e que o redirect para `tauri://localhost/` funciona; registrar o resultado no design.md (se falhar, parar e reabrir a decisão de auth).

## 2. Contrato e backend

- [x] 2.1 Atualizar `docs/openapi.yaml` (parâmetro `return`, resposta 400 do login, nota de cookie/CSRF do logout) e verificar com `make lint-api`.
- [x] 2.2 Ler `CORS_ORIGINS` em `config.go` e documentar em `env.example`; teste de `loadConfig` para lista vazia e com várias origens.
- [x] 2.3 Middleware CORS + preflight em `main.go`, com testes dos cenários de `cross-origin-access` (permitida, desconhecida, vazia, preflight); `make test` passa.
- [x] 2.4 Cookie `SameSite=None; Secure` condicional e `?return=` via cookie `login_return` em `auth.go`, com testes dos cenários de `user-auth` (retorno permitido, 400, sem parâmetro, cookie cross-site); `make test` passa.

## 3. Web

- [x] 3.1 `client.ts` com `baseUrl` de `VITE_API_URL` e `LoginPage` com `href`/`return` conforme o design; atualizar `client.test.ts`/`LoginPage` test para os dois modos (com e sem env) e rodar `make web-test`.

## 4. Desktop completo

- [x] 4.1 Configurar bundles Linux (deb/AppImage) e Windows (NSIS), nome e ícone finais, `beforeBuildCommand` com `VITE_API_URL`; targets `desktop-dev`/`desktop-build` no Makefile.
- [ ] 4.2 Verificar manualmente no bundle Linux: abre, loga com a Steam, lista os jogos e mantém a sessão após reabrir. Documentar no README/CLAUDE.md os comandos e que o bundle Windows não foi verificado nesta máquina.
