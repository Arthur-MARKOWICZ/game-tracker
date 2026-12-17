# Proposal

## Why

O login já cria o usuário e guarda o SteamID, mas o sistema ainda não sabe quais jogos ele tem nem quanto tempo jogou: não existe tabela de jogos nem código que chame `GetOwnedGames`/`GetRecentlyPlayedGames` para gravar. Sem isso, `GET /games` e as próximas issues (conquistas, snapshots, dashboard) não têm dados. É a issue 6 "Provider Steam: jogos e tempo de jogo".

## What Changes

- Nova tabela `games` (por usuário e plataforma) com nome, imagem, minutos totais e minutos das últimas duas semanas.
- Provider Steam que busca a biblioteca (`GetOwnedGames` com `include_appinfo`) e os jogados recentemente (`GetRecentlyPlayedGames`) e faz upsert em `games`.
- A sincronização roda uma vez logo após o login (no callback), em modo "melhor esforço": falha da Steam não impede o login.
- Perfil com "Detalhes do jogo" privado: nada é gravado e nada falha.
- Interface mínima `Provider` (só `Games`) em Go, implementada pela Steam; a issue 4 (interface completa + fake) não existe ainda e estende esta.

## Capabilities

### New Capabilities
- `steam-games-sync`: buscar jogos e tempo de jogo de um usuário Steam e gravá-los no banco.

### Modified Capabilities
Nenhuma. O disparo no callback de login está descrito em `steam-games-sync`; os requisitos de `user-auth` não mudam.

## Impact

- Código: `backend/cmd/server` (provider Steam, store de jogos, chamada no callback), `backend/migrations` (migration `000003_games`).
- Contrato: `docs/openapi.yaml` não muda (nenhum endpoint novo).
- Dependências: nenhuma.
- Fora de escopo: `GET /games` e filtros, conquistas e % de 100%, snapshots/histórico de horas e job periódico (issue 8), remoção de jogos que saíram da conta, outros providers.
