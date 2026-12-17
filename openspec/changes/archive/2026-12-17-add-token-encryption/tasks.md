# Tasks

## 1. Configuração

- [x] 1.1 Em `config.go`, ler `TOKEN_ENCRYPTION_KEY` (base64, 32 bytes); vazia = sem chave; inválida = erro de config. Teste em `server_test.go`/teste de config no estilo existente.
- [x] 1.2 Adicionar `TOKEN_ENCRYPTION_KEY` ao `env.example` (com comando para gerar: `openssl rand -base64 32`) e ao `docker-compose.yml`.

## 2. Cifra e armazenamento

- [x] 2.1 Migration `000006_user_tokens` (up/down) com a tabela e `ON DELETE CASCADE`.
- [x] 2.2 `tokens.go`: `tokenCipher` com `seal`/`open` (AES-GCM, nonce prefixado, AAD usuário+provider) e `errNoTokenKey` quando sem chave.
- [x] 2.3 `tokens.go`: métodos `pgStore` `setToken`, `token`, `deleteToken` usando o cifrador; `main.go` monta o cifrador a partir da config.

## 3. Testes

- [x] 3.1 `tokens_test.go`: roundtrip, nonce distinto, chave errada falha, AAD trocado falha, sem chave retorna `errNoTokenKey`.
- [x] 3.2 Rodar `make test` e conferir que `GET /health` segue respondendo com e sem a chave.
