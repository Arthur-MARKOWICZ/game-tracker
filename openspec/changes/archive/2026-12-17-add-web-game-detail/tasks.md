# Tasks

## 1. Dados e lógica

- [x] 1.1 Adicionar `useAchievements(gameId)` em `web/src/api/queries.ts`. Verificação: teste com mock de `api.GET` cobrindo sucesso, 401 e 404.
- [x] 1.2 Criar `web/src/lib/achievements.ts` com a separação em desbloqueadas/bloqueadas e a ordenação. Verificação: `lib/achievements.test.ts` cobre ordenação, lista vazia e `unlockedAt`/`rarityPercent` ausentes.

## 2. Tela de detalhe

- [x] 2.1 Criar o componente de conquista (ícone, nome, descrição, raridade, data; oculta sem descrição → "Conquista oculta"; bloqueada atenuada) em `GameParts.tsx` ou arquivo próprio. Verificação: teste de componente para desbloqueada, bloqueada, oculta e sem raridade.
- [x] 2.2 Criar `web/src/pages/GamePage.tsx` com cabeçalho (capa, horas, barra, %, "x de y"), seções, estados de carregando/erro/vazio, 404 ("Jogo não encontrado") e redirecionamento de 401 ao login. Verificação: `GamePage.test.tsx` cobre cada cenário do spec `web-game-detail`.
- [x] 2.3 Registrar a rota `/games/:gameId` em `App.tsx` e estilizar seguindo os temas existentes (`styles.css`). Verificação: abrir a rota em `npm run dev` nos temas disponíveis, sem regressão visual na biblioteca.

## 3. Navegação

- [x] 3.1 Tornar `GameRow` e os cards da `Shelf` links para o detalhe e adicionar o link "Biblioteca" no detalhe. Verificação: testes em `LibraryPage.test.tsx` clicando numa linha e num card e voltando.
- [x] 3.2 Rodar `npm test` e `npm run build` em `web/`. Verificação: ambos passam sem erros de tipo.
