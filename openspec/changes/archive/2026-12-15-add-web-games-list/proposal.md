# Proposal

## Why

O backend já expõe `GET /games` (contrato em `docs/openapi.yaml`), mas não existe cliente web. Sem a tela de lista, ninguém vê horas e % de conquistas. É a issue "Web React: lista de jogos com horas e % de conquistas".

## What Changes

- Novo projeto `web/` (Vite + React + TypeScript) com cliente gerado a partir do OpenAPI.
- Tela de login (redireciona para `/auth/steam/login`) e aviso quando `gameDetailsPublic` é falso.
- Tela Biblioteca: prateleira "Jogando agora" no topo e lista com capa, horas, barra e % de conquistas.
- Filtros (Todos, Jogando agora, 100%) e ordenação (nome, horas, conclusão).
- Dois temas: Steam (padrão) e Meia-noite (escuro), por variáveis CSS.

## Capabilities

### New Capabilities
- `web-games-library`: lista de jogos do usuário no web, com filtros, ordenação, destaque dos jogos em andamento e temas.

### Modified Capabilities
Nenhuma. O contrato da API não muda.

## Impact

- Código: pasta `web/` nova; `Makefile` ganha alvos do web.
- API: só consumo de `GET /me` e `GET /games`.
- Dependências: React, Vite, TanStack Query e um gerador de cliente OpenAPI.
- Fora de escopo: detalhe do jogo, dashboard, botão de sincronizar (não há endpoint no contrato).
