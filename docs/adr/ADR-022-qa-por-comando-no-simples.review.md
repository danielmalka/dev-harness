# Revisão de documento: ADR-022, rodada 1

- Revisor: document-validator (claude, Opus); o revisor configurado (cli:agy/gemini-4-hydrogen-medium) ficou not-run (rate_limited, 429) e o dono escolheu o validador do kit para esta validação (2026-12-14).
- Fonte: brief de 2026-12-14 (Fatia D e decisões do dono), PRD-037, ADR-020, ADR-021.

## Compreensão
- O documento propõe que, no simples, o `qa-verifier` deixe de ser chamado quando quatro condições valem juntas, lidas pelo `dh` depois do `builder`: triagem SIMPLES não forçada; todo item do critério com `prova: <chave>` real; comandos com saída 0; diff sem tamanho, veto nem caminho crítico. Selo novo `provado`, distinto de `verificado`; estado continua `verified`. As travas de tamanho e veto passam do TS do mod para Go no `dh`, que também lê o V5 do guia na revisão base. Qualquer falha volta ao fluxo do ADR-021.
- Seções não parafraseadas: nenhuma.
- Seção de documentação: presente (§4), incompleta (P3, P4, P5).

## Achados

### BLOCKING: §5 diz que o teto da eval da fatia D ainda está "a perguntar", mas ele já foi aprovado
- P1
  - Categoria: conflict
  - Local: §5, linha 75
  - Evidência: brief decisão 6 e PRD-037 R5 fixam US$ 40 depois da D.
  - Sugestão: registrar o teto de US$ 40, 8 casos, 3 rodadas, só quando o dono mandar.
  - Reportado por: claude

### BLOCKING: a lista de vetos da condição 4 diverge do PRD-037 R22
- P2
  - Categoria: conflict
  - Local: §3, condição 4, linha 38
  - Evidência: o ADR lista V1, V2, V3, V4, V8 e V5; o PRD R22 diz V1 a V9; não se explica onde V6, V7 e V9 ficam cobertos.
  - Sugestão: dizer que V6, V7 e V9 são vetos do pedido, cobertos pela condição 1; alinhar o PRD.
  - Reportado por: claude

### BLOCKING: `.agents/coordinator.md:49` está na fonte e falta na §4
- P3
  - Categoria: gap
  - Local: §4, item `.agents/coordinator.md`
  - Evidência: o brief e o PRD R25 citam `:49`; o ADR não.
  - Sugestão: incluir `:49` ou dizer por que não muda.
  - Reportado por: claude

### BLOCKING: `.commands/build.md:15` fica obsoleto e não aparece na §4
- P4
  - Categoria: gap
  - Local: §4
  - Evidência: `build.md:15` manda 1 `qa-verifier` cego em todo simples, o que fica falso para o caso `provado`.
  - Sugestão: incluir `build.md:15` e conferir os outros comandos da lista do ADR-020 §4.
  - Reportado por: claude

### NON-BLOCKING: a §4 aponta para o lugar errado do `auditBrief` e omite documentos que o PRD lista
- P5
  - Categoria: organization
  - Local: §4
  - Evidência: `auditBrief` está em `evals/ab-impact/scripts/triage_log.go:73-81`, não só em `route.go:136`; faltam `CHANGELOG.md` e as notas de emenda no ADR-020 e ADR-021.
  - Sugestão: corrigir a referência e acrescentar os documentos.
  - Reportado por: claude

## Não levantado (resumo)
Fatos da §1 conferidos no código; decisões do dono, aceite da fatia D, dependência de B e C, portabilidade e critérios de §5 coerentes com a fonte.

Status da revisão: changes required

# Rodada 2 (reentrada)

- Revisor: document-validator (claude, Opus).

## Compreensão
- Paráfrase confere: no simples, o `qa-verifier` é dispensado quando valem juntas a linha SIMPLES não forçada, `prova: <chave>` em todo item, comandos com saída 0 e diff sem tamanho, veto de caminho ou palavra, caminho crítico nem toque em `project.yaml`/`review_guide`; selo `provado`, estado `verified`; travas portadas do TS do mod para Go no `dh`; qualquer falha volta ao fluxo do ADR-021.

## Achados
- P1 [applied]: §5 traz o teto de US$ 40 (8 casos, 3 rodadas, com o juiz), só quando o dono mandar.
- P2 [applied]: §3 condição 4 diz que V6, V7 e V9 são vetos do pedido, cobertos pela condição 1; PRD R22 alinhado.
- P3 [applied]: §4 explica por que `coordinator.md:49` não muda.
- P4 [applied]: §4 inclui `.commands/build.md:15` e explica os comandos que não mudam.
- P5 [pending, non-blocking]: §4 cita o `auditBrief` só por `route.go:136` (definição em `triage_log.go:73-81`) e não lista `CHANGELOG.md` nem as notas de emenda no ADR-020 §3 e no ADR-021. Reportado por: claude

Status da revisão: approved
