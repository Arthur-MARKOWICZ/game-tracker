# Design

## Contexto

O contrato (`docs/openapi.yaml`) já define `GET /games` (query `filter=completed|playing`, `sort=name|hours|completion`, `order`) e `GET /me`, com sessão por cookie HttpOnly. `Game` traz `hoursPlayed`, `playingNow`, `achievementsUnlocked/Total`, `completionPercent` (nulo sem conquistas) e `imageUrl`. Não há paginação nem campo de "última sessão". Motivação em `proposal.md`.

O layout foi escolhido em exploração no Paper (página "Issue 04 — Lista de jogos"): barra lateral e lista da Steam, com a prateleira "Jogando agora" do Xbox no topo.

## Metas / Não metas

**Metas:**
- Lista legível para centenas de jogos, com dados reais da API.
- Trocar de tema sem mexer em componentes.

**Não metas:**
- Detalhe do jogo, dashboard, mobile, desktop (Tauri) e botão de sincronizar.
- Paginação ou virtualização (o contrato devolve tudo).

## Decisões

### Layout
- **Barra lateral + prateleira "Jogando agora" + lista**, não grid de capas nem tabela densa. Lista mostra horas e % lado a lado, que é o objetivo da issue; a prateleira dá destaque ao que está em andamento.
- **Prateleira** = jogos com `playingNow`, até 3 cards. Sem jogos em andamento, a prateleira some.
- **Sem "última sessão" nos cards**: o contrato não tem o campo. Mostrar só horas e %.
- **Jogo sem conquistas** (`completionPercent` nulo): mostra "—" no lugar da barra.
- **Sem botão "Sincronizar"** no v1: não há endpoint.

### Filtros da barra lateral
- **Todos os filtros e a ordenação rodam no cliente**: `GET /games` é chamado uma vez, sem `filter`/`sort`/`order`, porque a lista vem inteira e as contagens já exigem a lista completa. Em andamento (0 < % < 100) e Nunca jogados (`hoursPlayed` = 0) não existem no contrato. Alternativa descartada: mandar `filter`/`sort` à API (duas fontes de regra, e a ordenação com "sem percentual no fim" fica só no cliente de qualquer forma).
- **Contagens** da barra lateral saem da mesma lista.
- **Plataformas**: só Steam ativo; RetroAchievements e Xbox aparecem desabilitados até existirem providers.

### Stack
- **Vite + React + TypeScript**, como pede o backlog. Sem framework com SSR: app atrás de login.
- **Cliente gerado do OpenAPI** (`openapi-typescript` + `openapi-fetch`): tipos vêm do contrato, sem escrever à mão. Alternativa descartada: tipos manuais (divergem do contrato).
- **TanStack Query** para cache e estado de carregamento/erro. Alternativa descartada: `useEffect` + `fetch` (repete loading, erro e cache em cada tela).
- **Rotas** com React Router: `/login`, `/` (biblioteca). O detalhe do jogo entra na issue seguinte.
- **Autenticação**: `credentials: "include"`; em 401 de `/me` ou `/games`, redireciona para `/login`. Sem token em localStorage (regra do contrato).
- **Dev**: proxy do Vite para `localhost:8080`, para o cookie ser do mesmo domínio.

### Estilo e temas
- **CSS com variáveis (tokens)**, sem biblioteca de componentes: o desenho é pequeno e próprio. Componentes só usam `var(--...)`; o tema é um atributo `data-theme` no `<html>`.
- **Temas**: `steam` (padrão) e `midnight` (escuro, opção D3 do Paper). Escolha salva em `localStorage`; sem preferência salva, usa `steam`.
- **Fontes**: Inter Tight (títulos), Inter (corpo), mono para números e horas.

| Token | `steam` | `midnight` |
|---|---|---|
| `--bg` | `#1B2838` | `#0A1020` |
| `--bg-side` | `#171D25` | `#060A15` |
| `--panel` | `#2A3441` | `#151D33` |
| `--line` | `#243142` | `#1A2440` |
| `--text` | `#FFFFFF` | `#FFFFFF` |
| `--text-soft` | `#C6D4DF` | `#C9D3EA` |
| `--text-muted` | `#8394A5` | `#8B98B6` |
| `--accent` | `#66C0F4` | `#7AA2FF` |
| `--accent-text` | `#10202E` | `#0A1330` |
| `--selected` | `#2F6B94` | `#2B4A9C` |
| `--done` | `#A4D007` | `#A4D007` |

- **Acessibilidade**: contrastes medidos (WCAG): `--text-soft` ≥ 8,3:1 sobre `--bg` e `--panel`; `--text-muted` 4,8:1 (steam) e 6,6:1 (midnight) sobre `--bg`, mas só 4,05:1 sobre `--panel` no tema steam, então `--text-muted` não é usado sobre `--panel`. A barra de progresso tem `role="progressbar"` e o % também em texto.

## Riscos / Trade-offs

- [Filtros "Em andamento" e "Nunca jogados" no cliente divergem do servidor] → são regras simples sobre a mesma lista; mover para a API se a lista crescer.
- [Lista sem paginação com muitos jogos] → renderização simples é suficiente para centenas; virtualizar só se medir lentidão.
- [Cookie de sessão com proxy no dev e domínio diferente em produção] → definir `SameSite` e domínio na issue de deploy; no dev o proxy resolve.
- [Capas ausentes (`imageUrl` opcional)] → placeholder com a inicial do jogo.
- [Aviso de perfil privado esquecido] → banner fixo no topo da biblioteca enquanto `gameDetailsPublic` for falso.

## Perguntas em aberto

- Nome final do tema escuro na interface ("Meia-noite") e se haverá seleção automática pelo sistema.
