# Design

## Context

O backend é um único pacote `main` em `backend/cmd/server`; `pgStore` encapsula o SQL e a config vem de `loadConfig(getenv)`. Hoje não há nenhum token de terceiro no banco (só `sessions.token_hash`, que é hash de cookie, não segredo reversível). Os providers que vão usar isto (RA, Xbox) ainda não existem.

## Goals / Non-Goals

**Goals:**
- Nenhum token de terceiro em texto puro no banco, com a chave só no ambiente.
- API interna mínima (set/get/delete) que os providers futuros chamam.

**Non-Goals:**
- Endpoints HTTP, UI, rotação de chave, KMS, cifra de outros campos.

## Decisions

- **AES-256-GCM da stdlib**, nonce de 12 bytes aleatório prefixado ao texto cifrado numa única coluna `bytea`. Sem dependência nova. Alternativa descartada: `pgcrypto` (a chave passaria pelo SQL e pelos logs do Postgres).
- **AAD = `userID + ":" + provider`**: impede copiar o cifrado de uma linha para outra. Custo: uma concatenação.
- **Tabela `user_tokens(user_id, provider, ciphertext, updated_at)`, PK `(user_id, provider)`**, `ON DELETE CASCADE`. Regravar usa `ON CONFLICT DO UPDATE`. Uma tabela serve a todos os providers; `provider` é texto livre ("retroachievements", "xbox").
- **Chave opcional no boot**: quem só usa Steam não precisa configurar nada. Chave presente e inválida falha no `loadConfig` (mesmo padrão do `SYNC_INTERVAL`). Sem chave, o cifrador devolve `errNoTokenKey` em cada operação.
- **Código em `tokens.go`**: tipo `tokenCipher` (seal/open) puro e testável sem banco, mais métodos em `pgStore`. Sem interface nova até o primeiro provider precisar de fake.

## Risks / Trade-offs

- Perder ou trocar a chave torna os tokens ilegíveis; o usuário precisa informá-los de novo. Aceito (sem rotação nesta change; documentar no `env.example`).
- Sem testes de integração com Postgres no repo para esta parte; o teste do cifrador cobre a lógica não trivial, e o SQL é simples (upsert).
