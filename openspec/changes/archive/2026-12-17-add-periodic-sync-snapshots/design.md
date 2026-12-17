# Design

## Context

`main.go` monta `a.sync`: `st.games` → `upsertGames` → goroutine `syncAchievements` (timeout 5 min). `syncAchievements` já foi escrito para ser reusado pelo job. `upsertGames` faz um batch numa transação. A tabela `games` tem uma linha por usuário/plataforma/appid e guarda só o total atual. `config.go` lê env via `getenv` injetável. Ver proposal.md para motivação.

## Goals / Non-Goals

**Goals:**
- Um ciclo periódico que reaproveita o mesmo caminho de sync do login.
- Snapshot de minutos por jogo a cada sync de jogos.

**Non-Goals:**
- Endpoint de histórico, poda/compactação de snapshots, fila ou scheduler externo, paralelismo entre usuários.

## Decisions

1. **Goroutine com `time.Timer`, em `job.go`**, sem biblioteca de cron. Laço: sincroniza todos, espera `interval`, repete; como a espera começa depois do ciclo, ciclos nunca se sobrepõem. Primeiro ciclo ao subir. Para com o `context` do processo. Alternativa: `time.Ticker` (sobrepõe se o ciclo demora) ou cron externo (dependência/infra a mais).
2. **Função única `syncUser(ctx, u)`** extraída do `a.sync` do `main.go` (jogos + conquistas). O login a chama com o conquistas em goroutine, como hoje; o job a chama com conquistas **síncronas** (já estamos em segundo plano, e isso mantém o ciclo sequencial e dentro do limite). Implementação: parâmetro booleano ou o job chamar `syncAchievements` direto depois de `upsertGames`; escolher o que gerar menos código.
3. **Limite da Steam**: usuários um por vez; dentro do usuário vale a concorrência 5 de `syncAchievements`. Chave Steam permite 100 mil chamadas/dia; com amigos e 6h cabe com folga. Sem tratamento especial de HTTP 429 agora (`shortcut:` no código; tratar quando aparecer).
4. **Usuários**: `store.allUsers(ctx)` lê `users` (id, steam_id). Usuário com perfil privado cai no comportamento existente: `games()` devolve vazio e `upsertGames` retorna sem gravar, logo sem snapshot e sem chamadas de conquistas (`playedGameIDs` vazio).
5. **Snapshot dentro do `upsertGames`**, na mesma transação, via `INSERT INTO playtime_snapshots (game_id, playtime_minutes) SELECT id, playtime_minutes FROM games WHERE user_id=$1 AND provider=$2 AND external_id = ANY($3)` depois do batch (ou `RETURNING id` no upsert). Atomicidade garante que total e snapshot nunca divergem. Login e job gravam igual.
6. **Esquema** (`000005_playtime_snapshots`): `playtime_snapshots(id bigserial pk, game_id uuid not null references games on delete cascade, captured_at timestamptz not null default now(), playtime_minutes integer not null)` e índice `(game_id, captured_at)`. Minutos, como em `games`; conversão para horas fica no endpoint futuro.
7. **Sempre grava, mesmo sem mudança**: simples e dá ponto por ciclo para o gráfico; custo ~4 linhas/dia/jogo. Alternativa: gravar só quando muda, descartada porque o gráfico semanal precisaria preencher lacunas e a spec "2 execuções = 2 pontos" ficaria falsa.
8. **Config**: `syncInterval time.Duration` via `time.ParseDuration`, padrão `6h`, `0` desliga, negativo ou inválido é erro de `loadConfig`. O job só inicia se `steamAPIKey != ""` e intervalo > 0.
9. **Testes**: `loadConfig` (padrão, válido, 0, inválido, negativo); função do ciclo com fakes (2 usuários, falha no primeiro, o segundo sincroniza; contexto cancelado interrompe); sem sobreposição verificada por construção do laço. SQL do snapshot verificado no Postgres do `make dev`.

## Risks / Trade-offs

- [Tabela cresce sem limite] → `shortcut:` comentado; podar/compactar quando passar de alguns milhões de linhas.
- [Primeiro ciclo a cada restart chama a Steam para todos] → aceitável com poucos usuários; revisar se houver deploys muito frequentes.
- [Ciclo longo com muitos usuários] → sequencial por desenho; cresce linearmente, e o intervalo só conta após o fim.
- [Jogo removido da conta ganharia ponto falso] → só jogos devolvidos pela Steam são atualizados e snapshotados (`ANY($3)`).

## Migration Plan

Migration aditiva, roda no startup. Rollback: `000005` down (`DROP TABLE playtime_snapshots`) e remover o job; nada em `games` muda.
