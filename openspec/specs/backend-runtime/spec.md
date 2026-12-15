# backend-runtime Specification

## Purpose
Define como o servidor backend inicia: configuração por variáveis de ambiente, esquema do banco sempre atualizado antes de atender requisições e um endpoint de saúde que reflete a conexão com o Postgres.

## Requirements

### Requirement: Configuração por variáveis de ambiente
O backend SHALL ler sua configuração de variáveis de ambiente (`DATABASE_URL` obrigatória, `PORT` opcional com padrão `8080`) e MUST encerrar com erro claro, sem abrir a porta, se `DATABASE_URL` estiver ausente.

#### Scenario: Variável obrigatória ausente
- **WHEN** o backend inicia sem `DATABASE_URL`
- **THEN** o processo encerra com código de saída diferente de zero e uma mensagem indicando a variável faltante

#### Scenario: Porta padrão
- **WHEN** o backend inicia sem `PORT`
- **THEN** ele escuta na porta 8080

### Requirement: Migrations automáticas no startup
O backend SHALL aplicar todas as migrations pendentes ao iniciar, antes de aceitar requisições, tanto ao rodar no host quanto em Docker.

#### Scenario: Banco desatualizado
- **WHEN** o backend inicia com migrations ainda não aplicadas
- **THEN** elas são aplicadas e só depois o servidor passa a aceitar requisições

#### Scenario: Banco já atualizado
- **WHEN** o backend inicia sem migrations pendentes
- **THEN** nada é alterado no banco e o servidor sobe normalmente

### Requirement: Falha de migration impede a subida
Se uma migration falhar ou o banco estiver inacessível, o backend MUST encerrar com código de saída diferente de zero e NÃO SHALL aceitar requisições.

#### Scenario: Migration inválida
- **WHEN** uma migration pendente falha ao ser aplicada
- **THEN** o processo encerra com erro e a porta HTTP nunca é aberta

### Requirement: Endpoint de saúde
O backend SHALL expor `GET /health` que verifica a conexão com o Postgres: responde 200 com `{"status":"ok"}` quando o banco responde e 503 quando não responde dentro de um tempo limite curto.

#### Scenario: Banco disponível
- **WHEN** `GET /health` é chamado com o Postgres acessível
- **THEN** a resposta é 200 com `{"status":"ok"}`

#### Scenario: Banco indisponível
- **WHEN** `GET /health` é chamado e o Postgres não responde
- **THEN** a resposta é 503
