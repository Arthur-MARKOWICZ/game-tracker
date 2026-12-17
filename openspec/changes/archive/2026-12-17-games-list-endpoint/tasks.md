# Tasks

## 1. Consulta e handler

- [x] 1.1 Adicionar `listGames` ao `pgStore` e o tipo de resposta `Game`, mais o handler em `games.go` com `filter`/`sort`/`order`; verificar com testes unitários (fake store) cobrindo conversão de horas, `playingNow`, percentual nulo, filtro `completed`/`playing`, ordenação com nulos no fim e 400 em parâmetro inválido (`make test`).
- [x] 1.2 Registrar `GET /games` protegido por `a.require` em `main.go`; verificar com teste de que sem sessão responde 401 e com sessão devolve só os jogos do usuário.

## 2. Verificação ponta a ponta

- [x] 2.1 Com `make dev` e um usuário seed no Postgres local, verificar que `curl` com o cookie em `/games` devolve os jogos no formato do contrato, e que o web (`npm run dev`) lista os jogos; rodar `make test` e `make lint-api`.
