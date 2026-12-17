# Proposal

## Why

Web e desktop já cobrem login, biblioteca e detalhe (issues 10–13), mas o uso diário num amigo/jogador é no celular. A issue 15 pede um app Android em Kotlin + Jetpack Compose que mostre os mesmos dados da web, consumindo a mesma API.

## What Changes

- Novo projeto Android em `mobile/` (Gradle Kotlin DSL, módulo único `app`, Compose + Material 3, Navigation 3).
- Cliente HTTP e modelos gerados em build a partir de `docs/openapi.yaml` (openapi-generator, não versionado), sem escrever DTOs à mão.
- Login Steam numa `WebView` que abre `GET /auth/steam/login`; o cookie `session` fica no `CookieManager` do Android e um `CookieJar` do OkHttp o reaproveita nas chamadas da API.
- Telas: login, biblioteca (horas, % de conquistas, filtros 100%/jogando agora, ordenação) e detalhe do jogo (progresso, conquistas desbloqueadas/bloqueadas com raridade).
- URL da API configurável em build (`apiUrl`); debug usa `http://10.0.2.2:8080` com tráfego em texto claro liberado só em debug.
- `make mobile-build` (APK debug) e `make mobile-test` (testes unitários); `README`/CLAUDE.md com os comandos.

Sem mudanças em backend nem em `docs/openapi.yaml`: o contrato e o cookie de sessão atuais bastam.

## Capabilities

### New Capabilities
- `android-app`: aplicativo Android que autentica via Steam, lista os jogos do usuário e mostra o detalhe com conquistas usando a API existente.

### Modified Capabilities
<!-- Nenhuma: nenhum requisito de backend ou contrato muda. -->

## Impact

- Código: `mobile/` (novo), `Makefile`, `CLAUDE.md`/README.
- Dependências (só no app): Kotlin, Compose BOM, Navigation 3, OkHttp, kotlinx-serialization, Coil (capas), openapi-generator Gradle plugin. Nada novo no backend.
- Ambiente: JDK 21 e Android SDK já presentes na máquina; Gradle via wrapper.
- Segurança: nenhum segredo no app; a sessão é o mesmo cookie HttpOnly já usado no web, guardado no armazenamento privado do app.
- Fora de escopo: dashboard de horas, conexão RetroAchievements, login por Custom Tab/deep link/token, publicação na Play Store, assinatura de release, push, modo offline, tablet/dobráveis além do que o Compose entrega por padrão.
