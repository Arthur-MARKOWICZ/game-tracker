# local-dev-environment Specification

## Purpose
Garante que qualquer pessoa consiga subir o banco local e rodar os comandos básicos do projeto a partir da raiz do repositório, com a mesma estrutura de pastas para todas as plataformas.

## Requirements

### Requirement: Estrutura do monorepo
O repositório SHALL conter na raiz as pastas `backend/`, `web/`, `desktop/`, `mobile/` e `docs/`, versionadas mesmo quando ainda vazias.

#### Scenario: Clone limpo
- **WHEN** o repositório é clonado
- **THEN** as cinco pastas existem na raiz

### Requirement: Banco local via comando único
O comando `make dev` SHALL subir via Docker Compose um Postgres local e o backend, e retornar apenas quando ambos estiverem saudáveis (o banco aceitando conexões e o backend respondendo em `/health`).

#### Scenario: Subida do banco
- **WHEN** o desenvolvedor roda `make dev` com Docker disponível
- **THEN** um Postgres fica acessível na porta configurada, com o banco e o usuário definidos pelas variáveis de ambiente, e o backend responde 200 em `/health`

#### Scenario: Dados persistem entre reinícios
- **WHEN** o banco é parado e subido de novo
- **THEN** os dados gravados antes continuam disponíveis

### Requirement: Credenciais fora do git
A configuração do Postgres SHALL ser lida de variáveis de ambiente, documentada em `env.example`, e o arquivo `.env` real MUST ficar fora do controle de versão.

#### Scenario: Valores padrão de desenvolvimento
- **WHEN** nenhum `.env` existe
- **THEN** `make dev` ainda sobe o banco com os valores padrão de desenvolvimento

### Requirement: Comando de teste
O comando `make test` SHALL executar os testes do backend e terminar com sucesso quando todos passam; os demais módulos entram quando tiverem testes.

#### Scenario: Testes passam
- **WHEN** o desenvolvedor roda `make test` com os testes do backend passando
- **THEN** o comando termina com código de saída 0

#### Scenario: Sem código ainda
- **WHEN** o desenvolvedor roda `make test` e os módulos sem testes (web, desktop, mobile) continuam vazios
- **THEN** apenas os testes do backend são executados e o comando termina com código de saída 0 se passarem

#### Scenario: Teste falha
- **WHEN** algum teste do backend falha
- **THEN** `make test` termina com código de saída diferente de zero
