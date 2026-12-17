# Spec Delta

## ADDED Requirements

### Requirement: Navegação para o detalhe do jogo
A biblioteca SHALL permitir abrir o detalhe de um jogo a partir de cada linha da lista e de cada card da prateleira, e o detalhe SHALL oferecer o retorno à biblioteca.

#### Scenario: Abrir pela lista
- **WHEN** o usuário aciona uma linha da lista
- **THEN** o web navega para o detalhe daquele jogo

#### Scenario: Abrir pela prateleira
- **WHEN** o usuário aciona um card de "Jogando agora"
- **THEN** o web navega para o detalhe daquele jogo

#### Scenario: Voltar
- **WHEN** o usuário aciona "Biblioteca" no detalhe
- **THEN** o web volta à lista de jogos
