# Proposal

## Why

Web e mobile vão consumir a mesma API, e o `CLAUDE.md` exige que o contrato mude antes do código. Hoje só existe `GET /health`; sem `docs/openapi.yaml` as issues de login, Provider Steam e web React (04, 05, 08) não têm um alvo comum.

## What Changes

- Criar `docs/openapi.yaml` (OpenAPI 3.0.3) cobrindo a Fase 1: `GET /health`, login/logout Steam (OpenID), perfil, lista de jogos (com filtros e ordenação), conquistas de um jogo e histórico de horas de um jogo.
- Definir os schemas compartilhados (usuário, jogo, conquista, ponto de histórico, erro) e a autenticação por cookie de sessão.
- Adicionar `make lint-api` para validar o YAML.
- Registrar no `CLAUDE.md` o comando de validação.

Fora de escopo: implementar qualquer endpoint, gerar clientes (web/mobile), endpoints de RetroAchievements/Xbox/amigos (fases 2 e 3), paginação.

## Capabilities

### New Capabilities
- `api-contract`: contrato OpenAPI versionado em `docs/openapi.yaml`, válido e cobrindo os endpoints da Fase 1.

### Modified Capabilities
<!-- nenhuma: o comportamento do backend existente (/health) não muda -->

## Impact

- Novos: `docs/openapi.yaml`.
- Alterados: `Makefile` (alvo `lint-api`), `CLAUDE.md` (comandos).
- Sem mudança em código Go. Ferramenta de validação via `npx @redocly/cli` (não é adicionada como dependência do projeto).
