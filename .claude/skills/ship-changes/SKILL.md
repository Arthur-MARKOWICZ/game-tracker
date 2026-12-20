---
name: ship-changes
description: Entrega uma change do OpenSpec de ponta a ponta: testes primeiro (TDD, sem rodar), apply, suíte completa, verify + code-review + security-review em paralelo e archive. Use quando o usuário pedir para entregar, finalizar ou "shipar" uma change.
---

Rode as etapas em ordem. Pare e reporte se qualquer uma falhar; não pule etapas.
Velocidade: leia proposal/design/specs/tasks da change **uma vez** e reaproveite; não rode a suíte nem o verify mais vezes do que o descrito.

1. **Escolha a change**: use o nome dado pelo usuário; se faltar, rode `openspec list --json` e pergunte qual.
2. **Testes primeiro (TDD, só a escrita)**: invoque a skill `tdd-dev:tdd-dev` apenas para escrever os testes automatizados a partir dos specs/cenários da change (um por requisito/cenário relevante, seguindo os padrões de teste do projeto).
   - **Não rode os testes agora**: não há etapa "vermelho". Do TDD vale só "testes antes do código".
   - Os testes definem o alvo da implementação; não os altere no passo 3 só para passarem (só se estiverem errados em relação ao spec).
3. **Apply**: invoque `openspec-apply-change` até todas as tasks estarem concluídas.
   - Não rode a suíte completa a cada task; no máximo um teste/pacote isolado quando precisar destravar algo.
4. **Suíte completa (uma vez, no fim da implementação)**: rode `make test` (ou o equivalente; mobile só com `make mobile-test` se a change tocar `mobile/`). Rode **todos** os testes do projeto, não só os novos.
   - Falhou: corrija o código (ou o teste, se contradisser o spec) e rode de novo. Falha bloqueia o archive.
5. **Verify + Code review + Security review em paralelo** (são independentes; dispare na mesma mensagem, via subagentes quando possível):
   - `openspec-verify-change`.
   - `code-review` sobre o diff da change (nível padrão do skill).
   - `security-review`, **só** se `git diff` tocar tokens, autenticação, criptografia, SQL ou entrada externa.
6. **Consolide os achados**: corrija os achados reais (CRITICAL do verify e bugs/segurança do review); descarte falsos positivos explicando por quê.
   - Se corrigiu código, rode a suíte completa **uma vez** de novo; refaça o verify só se a correção mudou comportamento coberto por spec.
   - Se nada foi corrigido, não repita nada.
7. **Archive**: invoque `openspec-archive-change`.
8. **Commit/PR**: só se o usuário pedir.

Ao final, resuma: change, resultado de cada etapa, achados do review e o que ficou sem verificar.
