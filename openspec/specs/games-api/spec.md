# games-api Specification

## Purpose
Expõe pela API os jogos do usuário autenticado, com horas e progresso de conquistas, para que web, desktop e mobile leiam a biblioteca de uma só fonte.

## Requirements

### Requirement: Listagem dos jogos do usuário
`GET /games` SHALL devolver um array JSON com os jogos do dono da sessão, cada um no formato `Game` do contrato; um usuário sem jogos recebe `[]`. Sem sessão válida MUST responder 401 no formato de erro do contrato.

#### Scenario: Usuário com jogos
- **WHEN** um usuário com 2 jogos chama `GET /games` com sessão válida
- **THEN** a resposta é 200 com 2 itens e nenhum jogo de outro usuário

#### Scenario: Usuário sem jogos
- **WHEN** um usuário sem jogos gravados chama `GET /games`
- **THEN** a resposta é 200 com `[]`

#### Scenario: Sem sessão
- **WHEN** `GET /games` é chamado sem cookie de sessão válido
- **THEN** a resposta é 401

### Requirement: Campos de cada jogo
Cada item SHALL trazer `id`, `provider` (`steam` ou `retroachievements`), `name`, `imageUrl` (omitido se não houver), `hoursPlayed` em horas (minutos totais / 60), `playingNow` verdadeiro quando há minutos jogados nas últimas duas semanas, `achievementsUnlocked`, `achievementsTotal` e `completionPercent` (nulo quando o jogo não tem conquistas).

#### Scenario: Conversão de horas
- **WHEN** um jogo tem 90 minutos totais
- **THEN** `hoursPlayed` é 1.5

#### Scenario: Jogando agora
- **WHEN** um jogo tem 120 minutos nas últimas duas semanas
- **THEN** `playingNow` é verdadeiro; com 0 minutos recentes é falso

#### Scenario: Jogo sem conquistas
- **WHEN** um jogo não tem conquistas sincronizadas
- **THEN** `completionPercent` é nulo e `achievementsTotal` é 0

#### Scenario: Jogo de outra plataforma
- **WHEN** o usuário tem jogos Steam e RetroAchievements
- **THEN** `GET /games` lista os dois, cada um com seu `provider`

### Requirement: Filtro e ordenação
`GET /games` SHALL aceitar `filter` (`completed` = `completionPercent` 100; `playing` = `playingNow` verdadeiro), `sort` (`name`, `hours`, `completion`; padrão `name`) e `order` (`asc`, `desc`; padrão `asc`). Na ordenação por `completion`, jogos sem percentual MUST ficar no fim em qualquer ordem. Valor fora desses conjuntos MUST responder 400.

#### Scenario: Filtro concluído
- **WHEN** `GET /games?filter=completed` é chamado
- **THEN** só voltam jogos com `completionPercent` igual a 100

#### Scenario: Horas decrescente
- **WHEN** `GET /games?sort=hours&order=desc` é chamado
- **THEN** o jogo com mais horas vem primeiro

#### Scenario: Conclusão com jogo sem percentual
- **WHEN** `GET /games?sort=completion&order=desc` inclui um jogo com percentual nulo
- **THEN** esse jogo aparece depois dos que têm percentual

#### Scenario: Parâmetro inválido
- **WHEN** `GET /games?sort=foo` é chamado
- **THEN** a resposta é 400 no formato de erro do contrato

### Requirement: Provider Xbox na lista de jogos
`Game.provider` SHALL poder ser `xbox`, ao lado de `steam` e `retroachievements`, em `GET /games`, `GET /games/{id}` e no contrato `docs/openapi.yaml`.

#### Scenario: Jogo Xbox listado
- **WHEN** o usuário tem jogos sincronizados do Xbox
- **THEN** eles aparecem em `GET /games` com `provider: "xbox"` junto dos demais
