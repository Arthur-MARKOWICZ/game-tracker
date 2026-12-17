# Spec Delta

## Purpose

Entrega o web do game-tracker como aplicativo desktop instalável em Linux e Windows, usando a mesma API do web, sem lógica nativa própria.

## ADDED Requirements

### Requirement: Aplicativo desktop empacota o web
O projeto SHALL gerar um app Tauri que exibe o build de `web/` numa janela própria com nome e ícone do game-tracker, sem comandos nativos além dos exigidos pelo Tauri.

#### Scenario: App abre
- **WHEN** o app instalado é aberto
- **THEN** a janela exibe a tela de login (ou a biblioteca, se já houver sessão) do web

#### Scenario: Sem lógica nativa
- **WHEN** o código em `desktop/` é inspecionado
- **THEN** não há comandos Tauri personalizados nem plugins além dos exigidos para a janela

### Requirement: Instaladores para Linux e Windows
O projeto SHALL gerar pacotes instaláveis para Linux e Windows a partir de um único comando de build.

#### Scenario: Build de bundles
- **WHEN** `make desktop-build` é executado numa máquina Linux com as dependências do Tauri
- **THEN** são produzidos os pacotes Linux (`.deb`/AppImage) em `desktop/src-tauri/target/release/bundle/`

#### Scenario: Bundle Windows
- **WHEN** o mesmo build é executado numa máquina Windows
- **THEN** é produzido o instalador Windows (NSIS ou MSI)

### Requirement: Uso da API remota
O app desktop MUST usar a URL da API definida em build (`VITE_API_URL`, HTTPS) e SHALL permitir login com a Steam e listagem dos jogos contra esse backend.

#### Scenario: Login e lista
- **WHEN** o usuário clica em "Entrar com a Steam", conclui o login e volta ao app
- **THEN** o app mostra a lista de jogos do usuário

#### Scenario: Sessão persiste
- **WHEN** o app é fechado e reaberto dentro da validade da sessão
- **THEN** o usuário continua autenticado
