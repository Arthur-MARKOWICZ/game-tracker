# Spec Delta

## ADDED Requirements

### Requirement: Raridade e ocultação de conquistas
O schema de conquista SHALL informar a raridade global (percentual de jogadores que a desbloquearam) e se a conquista é oculta, além de ícone, desbloqueio e data.

#### Scenario: Schema de conquista
- **WHEN** o schema `Achievement` é consultado
- **THEN** ele inclui os campos de raridade global (0 a 100) e de conquista oculta
