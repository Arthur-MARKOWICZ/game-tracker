# Tasks

## 1. Conquistas

- [x] 1.1 Adicionar `gameOwned` e `listAchievements` ao `pgStore`, o tipo `Achievement` e o handler em `game_detail.go` (404 para UUID inválido/jogo alheio, `[]` sem conquistas); verificar com testes unitários (fake store) dos cenários de `achievements-api`, incluindo `unlockedAt` nulo e raridade arredondada (`make test`).

## 2. Histórico de horas

- [x] 2.1 Adicionar `listPlaytime` ao `pgStore` e o handler de `/playtime` reaproveitando a checagem de posse; verificar com testes dos cenários de `playtime-history-api` (ordem cronológica, horas = minutos/60, `[]`, 404, `make test`).

## 3. Rotas e verificação ponta a ponta

- [x] 3.1 Registrar as duas rotas com `a.require` em `main.go`; verificar com teste de 401 sem sessão e 404 para jogo de outro usuário.
- [x] 3.2 Com `make dev` e o usuário seed, inserir conquistas e snapshots e verificar com `curl` os dois formatos contra o contrato, que a página de detalhe do web (`npm run dev`) carrega, e rodar `make test` e `make lint-api`.
