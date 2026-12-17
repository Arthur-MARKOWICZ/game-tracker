# web-games-library Specification

## Purpose
Define o comportamento da tela de biblioteca do web: lista de jogos do usuário com horas e % de conquistas, destaque dos jogos em andamento, filtros, ordenação e temas visuais.

## Requirements

### Requirement: Acesso exige sessão
O web SHALL exibir a biblioteca apenas para usuário autenticado e MUST levar o visitante sem sessão para a tela de login.

#### Scenario: Visitante sem sessão
- **WHEN** a API responde 401 ao carregar a biblioteca
- **THEN** o web mostra a tela de login com a ação "Entrar com a Steam"

#### Scenario: Login
- **WHEN** o usuário aciona "Entrar com a Steam"
- **THEN** o navegador é levado ao início do login Steam definido no contrato

### Requirement: Aviso de perfil privado
O web SHALL avisar, de forma visível na biblioteca, quando o perfil do usuário não tem "Detalhes do jogo" público.

#### Scenario: Perfil privado
- **WHEN** o perfil retornado indica `gameDetailsPublic` falso
- **THEN** a biblioteca exibe um aviso explicando como tornar os detalhes públicos

#### Scenario: Perfil público
- **WHEN** o perfil retornado indica `gameDetailsPublic` verdadeiro
- **THEN** nenhum aviso é exibido

### Requirement: Lista de jogos com horas e conquistas
A biblioteca SHALL listar cada jogo com capa, nome, horas jogadas e % de conquistas, usando os dados da API.

#### Scenario: Jogo com conquistas
- **WHEN** um jogo tem `completionPercent` informado
- **THEN** a linha mostra as horas, uma barra de progresso e o percentual em texto

#### Scenario: Jogo sem conquistas
- **WHEN** um jogo tem `completionPercent` nulo
- **THEN** a linha mostra as horas e "—" no lugar da barra e do percentual

#### Scenario: Jogo sem capa
- **WHEN** um jogo não tem `imageUrl`
- **THEN** a linha mostra um marcador com a inicial do nome

#### Scenario: Jogo concluído
- **WHEN** um jogo tem 100% das conquistas
- **THEN** a linha o destaca como concluído

### Requirement: Prateleira de jogos em andamento
A biblioteca SHALL mostrar acima da lista uma prateleira com até 3 jogos marcados como jogando agora.

#### Scenario: Há jogos em andamento
- **WHEN** ao menos um jogo tem `playingNow` verdadeiro
- **THEN** a prateleira mostra até 3 deles, cada um com nome, horas e %

#### Scenario: Nenhum em andamento
- **WHEN** nenhum jogo tem `playingNow` verdadeiro
- **THEN** a prateleira não é exibida

### Requirement: Filtros da biblioteca
A biblioteca SHALL oferecer os filtros Todos, Jogando agora, 100% concluídos, Em andamento e Nunca jogados, cada um com a contagem de jogos.

#### Scenario: Filtro 100%
- **WHEN** o usuário seleciona "100% concluídos"
- **THEN** a lista mostra só jogos com 100% das conquistas

#### Scenario: Filtro Em andamento
- **WHEN** o usuário seleciona "Em andamento"
- **THEN** a lista mostra só jogos com % maior que 0 e menor que 100

#### Scenario: Filtro Nunca jogados
- **WHEN** o usuário seleciona "Nunca jogados"
- **THEN** a lista mostra só jogos com 0 hora jogada

#### Scenario: Contagens
- **WHEN** a biblioteca carrega
- **THEN** cada filtro mostra a quantidade de jogos que ele selecionaria, independente do filtro ativo

### Requirement: Ordenação da lista
A biblioteca SHALL ordenar a lista por nome, horas ou conclusão, em ordem crescente ou decrescente.

#### Scenario: Ordenar por horas
- **WHEN** o usuário escolhe ordenar por horas, decrescente
- **THEN** o jogo com mais horas aparece primeiro

#### Scenario: Jogos sem percentual na ordenação por conclusão
- **WHEN** a lista é ordenada por conclusão
- **THEN** jogos sem percentual ficam no fim, em qualquer sentido

### Requirement: Estados de carregamento, vazio e erro
A biblioteca SHALL indicar carregamento, lista vazia e falha de rede, sem deixar a tela em branco.

#### Scenario: Carregando
- **WHEN** a lista ainda não chegou
- **THEN** a tela mostra um indicador de carregamento

#### Scenario: Filtro sem resultados
- **WHEN** o filtro ativo não seleciona nenhum jogo
- **THEN** a lista mostra uma mensagem de vazio

#### Scenario: Falha da API
- **WHEN** a API falha com erro diferente de 401
- **THEN** a tela mostra uma mensagem de erro com ação para tentar de novo

### Requirement: Temas visuais
O web SHALL oferecer os temas Steam (padrão) e Meia-noite, e MUST lembrar a escolha do usuário entre visitas.

#### Scenario: Primeira visita
- **WHEN** não há tema salvo
- **THEN** o web usa o tema Steam

#### Scenario: Troca de tema
- **WHEN** o usuário escolhe o tema Meia-noite
- **THEN** a interface inteira muda de tema sem recarregar e a escolha é mantida na próxima visita

### Requirement: Acessibilidade da lista
A barra de progresso SHALL expor o valor para leitores de tela e o percentual MUST aparecer também como texto.

#### Scenario: Barra de progresso
- **WHEN** um jogo tem percentual informado
- **THEN** a barra tem papel de progresso com o valor atual e o texto do percentual é visível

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

### Requirement: Navegação para o dashboard
A biblioteca SHALL oferecer um link para `/dashboard`, e o dashboard MUST oferecer o caminho de volta à biblioteca.

#### Scenario: Ir ao dashboard
- **WHEN** o usuário aciona o link do dashboard na biblioteca
- **THEN** o web abre `/dashboard`

#### Scenario: Voltar
- **WHEN** o usuário aciona o link de volta no dashboard
- **THEN** o web abre a biblioteca
