# Spec Delta

## ADDED Requirements

### Requirement: Navegação para o dashboard
A biblioteca SHALL oferecer um link para `/dashboard`, e o dashboard MUST oferecer o caminho de volta à biblioteca.

#### Scenario: Ir ao dashboard
- **WHEN** o usuário aciona o link do dashboard na biblioteca
- **THEN** o web abre `/dashboard`

#### Scenario: Voltar
- **WHEN** o usuário aciona o link de volta no dashboard
- **THEN** o web abre a biblioteca
