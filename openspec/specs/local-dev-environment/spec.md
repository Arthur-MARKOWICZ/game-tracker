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
O comando `make dev` SHALL subir um Postgres local via Docker Compose e retornar apenas quando o banco aceitar conexões.

#### Scenario: Subida do banco
- **WHEN** o desenvolvedor roda `make dev` com Docker disponível
- **THEN** um Postgres fica acessível na porta configurada, com o banco e o usuário definidos pelas variáveis de ambiente

#### Scenario: Dados persistem entre reinícios
- **WHEN** o banco é parado e subido de novo
- **THEN** os dados gravados antes continuam disponíveis

### Requirement: Credenciais fora do git
A configuração do Postgres SHALL ser lida de variáveis de ambiente, documentada em `env.example`, e o arquivo `.env` real MUST ficar fora do controle de versão.

#### Scenario: Valores padrão de desenvolvimento
- **WHEN** nenhum `.env` existe
- **THEN** `make dev` ainda sobe o banco com os valores padrão de desenvolvimento

### Requirement: Comando de teste
O comando `make test` SHALL existir e terminar com sucesso enquanto não houver código testável, passando a executar os testes de cada módulo quando existirem.

#### Scenario: Sem código ainda
- **WHEN** o desenvolvedor roda `make test` num repositório sem testes
- **THEN** o comando termina com código de saída 0
