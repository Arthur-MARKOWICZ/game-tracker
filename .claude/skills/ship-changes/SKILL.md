---
name: ship-changes
description: Entrega uma change do OpenSpec de ponta a ponta: apply, verify, code-review, security-review (se tocar auth/tokens) e archive. Use quando o usuário pedir para entregar, finalizar ou "shipar" uma change.
---

Rode as etapas em ordem. Pare e reporte se qualquer uma falhar; não pule etapas.

1. **Escolha a change**: use o nome dado pelo usuário; se faltar, rode `openspec list --json` e pergunte qual.
2. **Apply**: invoque a skill `openspec-apply-change` até todas as tasks estarem concluídas.
3. **Verify**: invoque a skill `openspec-verify-change`. Se houver problemas CRITICAL, volte ao passo 2.
4. **Code review** (sempre depois do verify): invoque a skill `code-review` sobre o diff da change.
   - Corrija os achados reais; descarte falsos positivos explicando por quê.
   - Se corrigir algo, rode o verify de novo.
5. **Security review**: se a change toca tokens, autenticação, criptografia, SQL ou entrada externa, invoque a skill `security-review`.
6. **Testes**: rode `make test` (ou o comando equivalente do projeto). Falha bloqueia o archive.
7. **Archive**: invoque `openspec-archive-change`.
8. **Commit/PR**: só se o usuário pedir.

Ao final, resuma: change, resultado de cada etapa, achados do review e o que ficou sem verificar.
