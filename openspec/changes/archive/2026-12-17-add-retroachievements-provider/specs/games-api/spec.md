# Spec Delta

## MODIFIED Requirements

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
