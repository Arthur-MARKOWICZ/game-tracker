# Design

## Context

A API autentica só por cookie `session` (HttpOnly, `SameSite=Lax`, `Secure` quando `APP_URL` é HTTPS). O login é navegação top-level: `/auth/steam/login` → Steam → `/auth/steam/callback` (define o cookie) → redireciona para `APP_URL` (ou para a origem do `login_return`). `mobile/` hoje só tem `.gitkeep`. O app nativo não é "site", então `SameSite` e CORS não se aplicam ao OkHttp; só o `Secure` importa (exige HTTPS em produção).

## Goals / Non-Goals

**Goals:**
- Mesmos dados do web (login, biblioteca, detalhe) sem mudar backend nem contrato.
- Cliente gerado do `docs/openapi.yaml`, para o contrato continuar sendo a fonte única.

**Non-Goals:**
- Dashboard, RetroAchievements, login por token/Custom Tab, Play Store, offline, release assinado.

## Decisions

1. **Login em WebView, sem token.** Mantém o contrato de auth e zero mudança no backend. Alternativa (Custom Tab + deep link + Bearer) é mais padrão, mas exige novo contrato e código no backend; fica como evolução se a WebView for bloqueada pela Steam.
2. **`CookieManager` do Android como cookie store.** Um `CookieJar` do OkHttp lê/escreve em `android.webkit.CookieManager`; assim o cookie definido na WebView vale para a API e persiste em disco sem copiar nem guardar nada à mão. Logout = `removeAllCookies`.
3. **Detecção do fim do login em `shouldOverrideUrlLoading`.** Quando a WebView tenta navegar para uma URL que não é da Steam nem `/auth/steam/login` (o redirect pós-callback para `APP_URL`), o app cancela a navegação, chama `GET /me` e, se 200, conclui. Evita carregar o web dentro do app e não depende de `APP_URL` ser alcançável.
4. **Cliente gerado em build.** Plugin `org.openapi.generator`, gerador `kotlin` com `jvm-okhttp4` + `kotlinx_serialization`, saída em `build/` (não versionada), entrada `../docs/openapi.yaml`. Alternativa de DTOs/Retrofit à mão foi descartada por divergir do contrato. Se o gerador não lidar com o spec (ex.: `nullable` com `format: float`), ajustar opções antes de cair para modelos à mão.
5. **Arquitetura mínima:** módulo único `app`; um `ViewModel` por tela (login, biblioteca, detalhe) expondo `StateFlow` de estado (loading/erro/dados); sem Hilt nem camada de repositório — o cliente gerado é injetado à mão num `AppContainer` simples. Lógica pura (separar conquistas, formatar horas/percentual, decidir fim do login) em funções testáveis com JUnit.
6. **UI:** Compose Material 3, Navigation 3 com back stack `Login → Library → Detail(gameId)`, `enableEdgeToEdge()` com insets tratados, Coil para capas/ícones (URLs vêm da API).
7. **Config:** `apiUrl` via `-PapiUrl=` / `gradle.properties` → `BuildConfig.API_URL`; `network_security_config` com cleartext só em `src/debug`. Dev no emulador: backend com `APP_URL=http://10.0.2.2:8080` para o `return_to` do OpenID apontar para o próprio backend (que serve o callback).

## Risks / Trade-offs

- [Steam ou o WebView pode se comportar diferente de um navegador completo (ex.: user agent, 2FA via app Steam)] → spike inicial do login numa WebView real (emulador) contra o backend local; se falhar, reabrir a decisão 1.
- [Cookie `Secure` com `APP_URL` HTTPS: o `CookieManager` só o devolve para URLs HTTPS] → produção exige API HTTPS (já é o plano); dev usa HTTP sem `Secure`.
- [Gerador OpenAPI gera código verboso e demora no build] → saída fora do git e só o necessário (`apis`/`models`, sem docs/testes); aceitar o custo para manter o contrato único.
- [Sem backend real com conta Steam a verificação é parcial] → testes unitários cobrem a lógica; verificação ponta a ponta é manual no emulador e deve ser declarada como tal.
- [Cookies em texto no armazenamento do app] → o cookie fica no diretório privado do app (WebView storage); `allowBackup=false` para não cair em backup.

## Resultados da implementação

- Gerador: `jvm-okhttp4` + `kotlinx_serialization` com `enumPropertyNaming=UPPERCASE` (o enum `sort=name` colidia com `Enum.name`). O Kotlin 2.5 rejeita um `reified T` inferido como interseção no `ApiClient` gerado; um `doLast` em `openApiGenerate` troca `parseDateToQueryString(value)` por `<Any>` (marcado `shortcut:` no build).
- `compileSdk` 37.1 (Compose 1.13 e Coil 3.7 exigem); exige um **JDK completo** (a máquina só tinha JRE 21; usado o JDK 25 do cache do Gradle).
- **Android 17**: apps com target 37 não alcançam IPs privados (10.0.2.2) sem `ACCESS_LOCAL_NETWORK` concedida; declarada só no manifest debug e concedida por `adb pm grant`. Release usa HTTPS público e não precisa.
- Verificado no emulador (Android 17) contra o backend local: abertura sem sessão (401 → login), WebView carrega `/auth/steam/login`, sessão por cookie do `CookieManager` (injetado no banco do WebView, com usuário/sessão de teste removidos depois), biblioteca, filtro 100% pela API, detalhe com conquistas, voltar e logout.
- **Não verificado:** o fluxo Steam real (o backend local não tem `STEAM_API_KEY` e credenciais não podem ser digitadas pelo agente). Tarefa 2.3 e 5.2 seguem abertas até alguém concluir o login Steam no emulador.
