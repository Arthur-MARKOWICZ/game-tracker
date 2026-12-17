# Proposal

## Why

Os próximos providers (RetroAchievements, Xbox/OpenXBL) exigem que cada usuário informe um token ou API key pessoal. Esses segredos não podem ficar em texto puro no banco (regra do projeto). A camada de criptografia precisa existir antes dos providers, para que nenhum deles grave token sem ela.

## What Changes

- Nova variável de ambiente `TOKEN_ENCRYPTION_KEY` (32 bytes em base64) com a chave AES-256-GCM.
- Nova tabela `user_tokens` (usuário, provider, token cifrado, datas) via migration.
- Funções internas para gravar, ler e apagar o token de um usuário/provider, cifrando e decifrando com AES-GCM (nonce aleatório por gravação).
- A chave é opcional no boot (dev sem providers continua subindo); chave presente mas inválida impede a subida; gravar/ler token sem chave retorna erro.
- Fora de escopo: endpoints HTTP para o usuário informar tokens, rotação de chave e os providers em si (issues 14 e 17).

## Capabilities

### New Capabilities
- `token-encryption`: armazenamento de tokens de terceiros por usuário, sempre cifrados com chave vinda do ambiente.

### Modified Capabilities
<!-- nenhuma: nenhum comportamento exposto pela API muda -->

## Impact

- `backend/cmd/server`: `config.go` (nova env), novo `tokens.go` (cifra + store), `main.go` (montagem).
- `backend/migrations`: `000006_user_tokens`.
- `env.example` e `docker-compose.yml`: `TOKEN_ENCRYPTION_KEY`.
- Sem mudança em `docs/openapi.yaml` (nenhum endpoint novo) e sem dependência nova (stdlib `crypto/aes`, `crypto/cipher`).
