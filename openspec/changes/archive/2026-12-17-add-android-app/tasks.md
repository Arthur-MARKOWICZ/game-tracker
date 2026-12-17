# Tasks

## 1. Projeto e cliente gerado

- [x] 1.1 Criar o projeto Gradle em `mobile/` (wrapper, Kotlin DSL, módulo `app`, Compose BOM, `minSdk` 26, `allowBackup=false`, `apiUrl` → `BuildConfig.API_URL`, cleartext só em `src/debug`); verificar com `./gradlew :app:assembleDebug` e um `.gitignore` cobrindo `build/` e `.gradle/`.
- [x] 1.2 Configurar o openapi-generator (kotlin, `jvm-okhttp4`, kotlinx-serialization, entrada `../docs/openapi.yaml`, saída em `build/`) e verificar que `Game`, `Achievement` e `listGames`/`listAchievements`/`getMe`/`logout` compilam; anotar no design.md qualquer ajuste de opções.

## 2. Login e sessão

- [x] 2.1 `CookieJar` sobre `CookieManager` + `OkHttpClient` + `AppContainer`; tratar 401 limpando cookies e sinalizando "voltar ao login". Teste unitário da regra de 401 e do CookieJar com cookie store falso.
- [x] 2.2 Função pura `isLoginDone(url, apiHost)` (URL fora da Steam e de `/auth/steam/login`) com teste dos cenários de URL da Steam, login e redirect pós-callback.
- [ ] 2.3 Tela de login com botão e `WebView` (JS ligado, `shouldOverrideUrlLoading` usando 2.2, `GET /me` para confirmar); verificar manualmente no emulador contra `make dev` com `APP_URL=http://10.0.2.2:8080` que o login Steam conclui e a sessão persiste ao reabrir (registrar o resultado no design.md; se a WebView for bloqueada, parar e reabrir a decisão de auth).
- [x] 2.4 Splash/gate de sessão (`GET /me` ao abrir) e ação "Sair" (`POST /auth/logout` + `removeAllCookies`); verificar com teste do ViewModel de sessão (200, 401, logout).

## 3. Biblioteca

- [x] 3.1 `LibraryViewModel` (estado loading/erro/vazio/dados, filtro, ordenação → parâmetros de `listGames`) com testes usando API falsa para filtro, ordenação, vazio e erro.
- [x] 3.2 Tela da biblioteca em Compose (lista com capa Coil, horas, barra/“—”, chips de filtro, menu de ordenação, "Tentar de novo"); funções `formatHours`/`formatPercent` com teste unitário; verificar visualmente no emulador.

## 4. Detalhe

- [x] 4.1 `splitAchievements` (desbloqueadas/bloqueadas, ordenação por `unlockedAt`) e `GameDetailViewModel` (404 → "não encontrado", lista vazia) com testes unitários.
- [x] 4.2 Tela de detalhe e Navigation 3 (`Login → Library → Detail(gameId)`), edge-to-edge com insets; verificar no emulador a navegação lista → detalhe → voltar e os estados vazio/404.

## 5. Build e documentação

- [x] 5.1 Alvos `make mobile-build` (APK debug) e `make mobile-test` e documentar em CLAUDE.md/README (incluindo `apiUrl`, `10.0.2.2` e `APP_URL` do backend); verificar rodando ambos os alvos.
- [ ] 5.2 Verificação integrada: instalar o APK debug no emulador, logar, ver a biblioteca e um detalhe com dados reais; registrar o que não foi verificado (ex.: aparelho físico, release HTTPS).

## Workflow follow-up

- Arquivar a change após a revisão (`ship-changes`).
