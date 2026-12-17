# web-hours-dashboard Specification

## Purpose
Define a tela de dashboard do web com o histórico de horas por semana e os jogos mais jogados.

## Requirements

### Requirement: Acesso ao dashboard
O web SHALL exibir o dashboard em `/dashboard` apenas para usuário autenticado e MUST levar o visitante sem sessão ao login.

#### Scenario: Sessão expirada
- **WHEN** a API responde 401 ao carregar o dashboard
- **THEN** o web mostra a tela de login

### Requirement: Gráfico de horas por semana
O dashboard SHALL mostrar um gráfico de barras com as horas de cada semana devolvidas pela API, rotulando cada barra com a semana e o valor em horas, e oferecendo alternativa textual acessível.

#### Scenario: Histórico disponível
- **WHEN** a API devolve 12 semanas com horas
- **THEN** o gráfico mostra 12 barras proporcionais às horas, com a semana e o valor legíveis

#### Scenario: Sem horas no período
- **WHEN** todas as semanas devolvidas têm 0 horas
- **THEN** o dashboard informa que ainda não há histórico de horas em vez de um gráfico vazio

### Requirement: Jogos mais jogados
O dashboard SHALL listar os jogos mais jogados devolvidos pela API, com capa, nome e horas, cada um levando ao detalhe do jogo.

#### Scenario: Ranking exibido
- **WHEN** a API devolve jogos mais jogados
- **THEN** são listados na ordem recebida e cada um linka para `/games/:gameId`

### Requirement: Estados de carregamento e erro
O dashboard SHALL mostrar estado de carregamento e, em falha, uma mensagem com ação de tentar de novo.

#### Scenario: Falha na API
- **WHEN** a requisição falha com erro diferente de 401
- **THEN** o web mostra "Não foi possível carregar" e um botão "Tentar de novo" que refaz a requisição
