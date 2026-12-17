# Design

## Context

Hoje o web chama a API com `baseUrl: ""` (mesma origem; em dev o proxy do Vite) e o login é navegação top-level: `/auth/steam/login` → Steam → `/auth/steam/callback` (define cookie `session`, `SameSite=Lax`) → redireciona para `APP_URL`. O `return_to` do OpenID é `APP_URL + /auth/steam/callback` e é validado por igualdade exata. No Tauri o front roda em `tauri://localhost` (Linux/macOS) ou `http://tauri.localhost` (Windows), outra origem e outro site que a API HTTPS remota. Ver proposal.md.

## Goals / Non-Goals

**Goals:**
- Desktop abre, loga e lista jogos contra API remota, reaproveitando o web sem fork.
- Backend e web atuais seguem iguais quando `CORS_ORIGINS` e `VITE_API_URL` não estão definidas.

**Non-Goals:**
- Login pelo navegador do sistema/deep link, token em header, macOS, auto-update, assinatura de código.

## Decisions

1. **Cookie cross-site em vez de token.** `SameSite=None; Secure` + CORS com credenciais mantém o contrato de auth. Alternativa (Bearer token/deep link) exige novo contrato e código nativo, contra "sem lógica nativa".
2. **`SameSite=None` só quando `CORS_ORIGINS` não é vazia e `APP_URL` é HTTPS.** Quem não usa desktop mantém `Lax`.
3. **Retorno do login via cookie curto `login_return`.** O `return_to` do OpenID precisa continuar igual ao callback, então `GET /auth/steam/login?return=<origem>` valida contra `CORS_ORIGINS`, grava `login_return` (HttpOnly, Lax, ~10 min, Secure se HTTPS) e o callback lê, usa e apaga. Alternativa: pôr `return` na query do `return_to` — obriga a mexer na verificação da asserção.
4. **CORS à mão** num middleware pequeno (lookup na lista, `Vary: Origin`), sem biblioteca. Preflight responde 204 antes da autenticação.
5. **`VITE_API_URL` em build.** `client.ts` usa `baseUrl: import.meta.env.VITE_API_URL ?? ""`; `LoginPage` monta `href = base + "/auth/steam/login"` e, se `base` não é vazia, acrescenta `?return=${location.origin}`. Sem env, nada muda.
6. **`desktop/` mínimo:** `src-tauri` com `tauri.conf.json` (`frontendDist: ../../web/dist`, `beforeBuildCommand` roda o build do web com `VITE_API_URL`), sem comandos Rust próprios, e `@tauri-apps/cli` como dev dependency. Origens permitidas no backend: `tauri://localhost` e `http://tauri.localhost`.

## Risks / Trade-offs

- [Cookie de terceiros bloqueado em webviews (WebKitGTK no Linux, WKWebView) → login "funciona" mas a sessão não persiste] → primeira tarefa é um spike no Linux; se falhar, parar e reabrir a decisão (token por deep link) antes de seguir.
- [Com `SameSite=None`, `POST /auth/logout` passa a ser forjável por outro site → logout indesejado] → impacto baixo; mitigação: o CORS não libera nada a origens não listadas e o cookie é HttpOnly; revisar o texto de CSRF no openapi. Endpoints futuros que mudem estado precisarão de proteção própria.
- [Redirect do callback para `tauri://localhost/` pode ser bloqueado pelo webview] → coberto pelo spike; fallback é retornar a `https://tauri.localhost`.
- [Build Windows não verificável na máquina Linux] → gerar só o bundle Linux localmente e documentar o Windows para rodar em CI/máquina Windows; não declarar verificado.
- [Segredos] → `VITE_API_URL` é pública (embutida no bundle); nada secreto vai no desktop.
