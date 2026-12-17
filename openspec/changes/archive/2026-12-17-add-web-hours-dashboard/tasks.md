# Tasks

## 1. Contrato

- [x] 1.1 Adicionar `GET /stats/playtime` e os schemas (`PlaytimeStats`, `WeeklyHours`, `TopGame`) em `docs/openapi.yaml`
- [x] 1.2 Rodar `make lint-api` e `npm run gen:api` em `web/` para atualizar `schema.d.ts`

## 2. Backend

- [x] 2.1 Escrever teste de tabela de `weeklyHours` (crescimento, linha de base, semana vazia, total que diminui, ordem e 12 semanas)
- [x] 2.2 Implementar `weeklyHours` como função pura em `backend/cmd/server/`
- [x] 2.3 Adicionar consulta no store: snapshots por jogo e semana (13 semanas + linha de base) e top 5 jogos do usuário
- [x] 2.4 Implementar o handler `GET /stats/playtime` com `a.require` e registrar a rota
- [x] 2.5 Teste do handler: 401 sem sessão, isolamento entre usuários e resposta de exemplo

## 3. Web

- [x] 3.1 Adicionar `usePlaytimeStats` em `web/src/api/queries.ts`
- [x] 3.2 Criar `lib/` com formatação do rótulo da semana e teste
- [x] 3.3 Criar `DashboardPage` com gráfico de barras SVG, alternativa acessível, ranking de jogos e estados de carregando/vazio/erro
- [x] 3.4 Registrar a rota `/dashboard` em `App.tsx` e adicionar os links biblioteca ↔ dashboard
- [x] 3.5 Estilos em `styles.css` respeitando os temas existentes
- [x] 3.6 Testes do `DashboardPage` (barras, vazio, erro com retry, 401 → login, link para o jogo)

## 4. Verificação

- [x] 4.1 `make test`, `make lint-api` e `npm test`/`npm run build` em `web/` passando
