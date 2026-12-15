# Tasks

## 1. Projeto web e cliente da API

- [x] 1.1 Criar `web/` com Vite + React + TypeScript e verificar que `npm run build` em `web/` termina sem erros
- [x] 1.2 Gerar tipos e cliente a partir de `docs/openapi.yaml` (`openapi-typescript` + `openapi-fetch`) com um script `npm run gen:api`, e verificar que os tipos `Game` e `User` existem após rodar o script
- [x] 1.3 Configurar o proxy do Vite para `localhost:8080` e o cliente com `credentials: "include"`; verificar com `make dev` + `npm run dev` que `GET /me` chega ao backend
- [x] 1.4 Adicionar alvos `web-dev` e `web-test` ao `Makefile`, incluir `web-test` em `make test`, e verificar que `make test` roda backend e web

## 2. Lógica de lista (com testes)

- [x] 2.1 Implementar filtros no cliente (Todos, Jogando agora, 100%, Em andamento, Nunca jogados) e as contagens, com testes unitários cobrindo bordas (0%, 100%, `completionPercent` nulo, 0 hora)
- [x] 2.2 Implementar ordenação por nome, horas e conclusão, crescente e decrescente, com teste de que jogos sem percentual ficam no fim nos dois sentidos
- [x] 2.3 Implementar a seleção da prateleira (até 3 jogos com `playingNow`) com teste para 0, 2 e 5 jogos

## 3. Temas e estilo base

- [x] 3.1 Definir os tokens CSS dos temas `steam` e `midnight` conforme a tabela de `design.md`, aplicados por `data-theme` no `<html>`
- [x] 3.2 Implementar a troca de tema com persistência em `localStorage` (padrão `steam`) e teste de que a escolha sobrevive a um recarregamento simulado
- [x] 3.3 Conferir o contraste de texto dos dois temas (corpo ≥ 14px com `--text-soft`, mínimo 4,5:1) e registrar o resultado no PR

## 4. Telas

- [x] 4.1 Tela de login com a ação "Entrar com a Steam" que navega para `/auth/steam/login`; redirecionamento para `/login` em 401, com teste do redirecionamento
- [x] 4.2 Layout da biblioteca (barra lateral com coleções e plataformas, cabeçalho) e aviso de perfil privado quando `gameDetailsPublic` é falso, com teste dos dois casos
- [x] 4.3 Linha da lista (capa ou inicial, nome, horas, barra com `role="progressbar"`, %, "—" sem conquistas, destaque de 100%) com teste de renderização dos quatro cenários da spec
- [x] 4.4 Prateleira "Jogando agora" (oculta quando vazia) com teste de renderização
- [x] 4.5 Seletores de filtro e ordenação ligados à lógica da seção 2, e estados de carregamento, vazio e erro com ação de tentar de novo; verificar por teste de componente com a API simulada

## 5. Integração

- [x] 5.2 Rodar `make test` e `make lint-api` e verificar que ambos terminam com código 0

## Workflow follow-up

- Pendente até o backend ter login Steam, `/me` e `/games`: verificar manualmente com dados reais que a lista aparece, que filtros e ordenação funcionam e que os dois temas aplicam em todas as telas (era a tarefa 5.1).
- Arquivar a change após revisão e verificação.
