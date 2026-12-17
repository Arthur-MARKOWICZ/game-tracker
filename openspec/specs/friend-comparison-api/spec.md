# friend-comparison-api Specification

## Purpose
Expõe a amigos aceitos a biblioteca um do outro, os jogos em comum e a comparação de conquistas de um mesmo jogo, sem revelar dados de quem não é amigo.

## Requirements

### Requirement: Acesso restrito a amigos aceitos
Todas as rotas `/friends/{userId}/...` de leitura de dados SHALL responder 404 quando `{userId}` não é amigo aceito do usuário da sessão, inclusive quando é só pedido pendente ou quando o usuário não existe, sem distinguir os casos. Sem sessão MUST responder 401.

#### Scenario: Não amigo
- **WHEN** A chama `GET /friends/{C}/games` sem ser amiga aceita de C
- **THEN** a resposta é 404 sem dados de C

#### Scenario: Pedido pendente
- **WHEN** A tem só um pedido pendente para B e chama `GET /friends/{B}/games`
- **THEN** a resposta é 404

### Requirement: Biblioteca do amigo
`GET /friends/{userId}/games` SHALL devolver os jogos do amigo no mesmo formato e com os mesmos parâmetros `filter`, `sort` e `order` de `GET /games`.

#### Scenario: Jogos do amigo
- **WHEN** A, amiga de B, chama `GET /friends/{B}/games`
- **THEN** a resposta é 200 com os jogos de B e nenhum de A

#### Scenario: Ordenação
- **WHEN** A chama `GET /friends/{B}/games?sort=hours&order=desc`
- **THEN** o jogo de B com mais horas vem primeiro

### Requirement: Jogos em comum
`GET /friends/{userId}/shared-games` SHALL devolver os jogos que o usuário da sessão e o amigo têm com o mesmo `provider` e o mesmo identificador na plataforma. Cada item traz `gameId` (jogo do usuário da sessão), `provider`, `name`, `imageUrl` (se houver) e `mine` e `theirs`, cada um com `hoursPlayed` e `completionPercent` (nulo sem conquistas). Jogos só de um lado e jogos de plataformas diferentes MUST NOT aparecer.

#### Scenario: Dois jogos em comum
- **WHEN** A e B têm 3 jogos Steam cada, 2 deles iguais
- **THEN** a resposta lista 2 itens, cada um com os números de A em `mine` e de B em `theirs`

#### Scenario: Mesmo nome, plataformas diferentes
- **WHEN** A tem um jogo "Doom" na Steam e B tem "Doom" no Xbox
- **THEN** o jogo não aparece em jogos em comum

#### Scenario: Nada em comum
- **WHEN** A e B não têm jogo em comum
- **THEN** a resposta é 200 com `[]`

### Requirement: Comparação de conquistas de um jogo
`GET /friends/{userId}/shared-games/{gameId}/achievements`, com `gameId` sendo o jogo do usuário da sessão, SHALL devolver uma linha por conquista com `id`, `name`, `description`, `iconUrl`, `hidden`, `rarityPercent`, `mine` e `theirs`, cada lado com `unlocked` e `unlockedAt`. A lista MUST estar ordenada por `rarityPercent` crescente. `gameId` que não é do usuário da sessão ou que o amigo não tem MUST responder 404. Conquista presente só num dos lados MUST aparecer com `unlocked` falso no outro.

#### Scenario: Conquistas lado a lado
- **WHEN** A desbloqueou a conquista X e B não, no jogo em comum
- **THEN** a linha de X traz `mine.unlocked` verdadeiro com data e `theirs.unlocked` falso

#### Scenario: Amigo não tem o jogo
- **WHEN** A pede a comparação de um jogo que B não possui
- **THEN** a resposta é 404

#### Scenario: Jogo de outro usuário
- **WHEN** A informa um `gameId` que pertence a C
- **THEN** a resposta é 404

#### Scenario: Conquista só de um lado
- **WHEN** a conquista Y existe nos dados de A mas não nos de B
- **THEN** a linha de Y traz `theirs.unlocked` falso
