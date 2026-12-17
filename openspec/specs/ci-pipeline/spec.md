# ci-pipeline Specification

## Purpose
Verifica automaticamente cada push e pull request (testes do backend e do web e validação do contrato da API) antes de qualquer publicação.

## Requirements

### Requirement: Verificação em push e pull request
O CI SHALL rodar, em todo push para `main` e em todo pull request, os testes do backend contra um Postgres de serviço (incluindo os que usam `TEST_DATABASE_URL`), os testes do web e a validação de `docs/openapi.yaml`, e falhar se qualquer um falhar.

#### Scenario: Tudo passa
- **WHEN** um pull request tem testes e contrato válidos
- **THEN** o CI termina com sucesso

#### Scenario: Teste do backend falha
- **WHEN** um teste Go falha
- **THEN** o CI termina com falha e nenhum deploy é disparado

#### Scenario: Contrato inválido
- **WHEN** `docs/openapi.yaml` não valida
- **THEN** o CI termina com falha
