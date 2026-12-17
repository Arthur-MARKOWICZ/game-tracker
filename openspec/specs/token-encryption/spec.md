# token-encryption Specification

## Purpose
Guardar tokens de terceiros (OpenXBL, RetroAchievements) por usuário de forma que nenhum apareça em texto puro no banco.

## Requirements

### Requirement: Tokens cifrados em repouso
O backend SHALL gravar o token de um usuário para um provider cifrado com AES-256-GCM, usando a chave de `TOKEN_ENCRYPTION_KEY` e um nonce aleatório por gravação. O valor em texto puro MUST NOT ser persistido nem logado.

#### Scenario: Gravar e ler
- **WHEN** um token é gravado para (usuário, provider) e depois lido
- **THEN** o valor lido é igual ao original e a coluna no banco não contém o texto original

#### Scenario: Mesmo token, cifras diferentes
- **WHEN** o mesmo token é gravado duas vezes
- **THEN** os bytes cifrados armazenados são diferentes entre as gravações

#### Scenario: Regravar substitui
- **WHEN** já existe token para (usuário, provider) e um novo é gravado
- **THEN** a leitura devolve o novo valor e existe uma só linha para o par

#### Scenario: Apagar
- **WHEN** o token de (usuário, provider) é apagado
- **THEN** a leitura seguinte informa que não há token

#### Scenario: Usuário removido
- **WHEN** o usuário é removido
- **THEN** seus tokens são removidos junto

### Requirement: Integridade e chave errada
O backend SHALL rejeitar a leitura de um token adulterado ou cifrado com outra chave, sem devolver dados parciais.

#### Scenario: Chave diferente
- **WHEN** um token cifrado com a chave A é lido com a chave B
- **THEN** a leitura falha com erro

#### Scenario: Troca entre linhas
- **WHEN** o texto cifrado de um (usuário, provider) é copiado para outro par
- **THEN** a leitura do outro par falha, pois o par é autenticado junto (AAD)

### Requirement: Configuração da chave
`TOKEN_ENCRYPTION_KEY` SHALL conter 32 bytes em base64. Sem a variável, o backend MUST subir normalmente, mas gravar ou ler tokens retorna erro explícito.

#### Scenario: Chave válida
- **WHEN** `TOKEN_ENCRYPTION_KEY` tem 32 bytes em base64
- **THEN** o backend sobe e as operações de token funcionam

#### Scenario: Chave ausente
- **WHEN** `TOKEN_ENCRYPTION_KEY` está vazia
- **THEN** o backend sobe e uma operação de token retorna erro indicando chave não configurada

#### Scenario: Chave inválida
- **WHEN** `TOKEN_ENCRYPTION_KEY` não é base64 válido ou não decodifica para 32 bytes
- **THEN** o backend recusa subir com erro de configuração
