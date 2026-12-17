## ADDED Requirements

### Requirement: Provider Xbox na lista de jogos
`Game.provider` SHALL poder ser `xbox`, ao lado de `steam` e `retroachievements`, em `GET /games`, `GET /games/{id}` e no contrato `docs/openapi.yaml`.

#### Scenario: Jogo Xbox listado
- **WHEN** o usuário tem jogos sincronizados do Xbox
- **THEN** eles aparecem em `GET /games` com `provider: "xbox"` junto dos demais
