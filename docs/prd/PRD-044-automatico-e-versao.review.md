# Revisão do PRD-044 (automático e versão)

Status da revisão: approved

Revisor: cli:agy/gemini-4-hydrogen-medium
Documento: docs/prd/PRD-044-automatico-e-versao.md
Relatórios: <harness dir>/tasks/AUTO-5/reports/prd-review-agy-1.md, <harness dir>/tasks/AUTO-5/reports/prd-review-agy-2.md

## Rodada 1

## Veredito
- changes required
- Achados bloqueantes: 6
- Achados não bloqueantes: 2

## Achados

### BLOCKING: P1
- Categoria: gap
- Severidade: blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 4 (Docs)
- Evidência: seção de documentação não especificada — lista 13 arquivos sem descrever o que muda em cada um nem justificar `docs/adr/` e `docs/decisoes/`.
- Sugestão: especificar o que muda em cada caminho listado e declarar explicitamente se `docs/adr/` e `docs/decisoes/` mudam ou não e por quê.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P2
- Categoria: conflict
- Severidade: blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 1 (Problema), seção 2 (Aceite) e seção 3 (R15)
- Evidência: versão `2.3.0` atribuída a "pedido do dono" e marcada como requisito sem respaldo na fonte. `owner's words` não cita `2.3.0` nem pede que as quatro mudanças saiam juntas nessa versão.
- Sugestão: remover "a pedido do dono" da seção 1 e tratar `2.3.0` como `[suggestion]`/premissa (ou confirmar com o dono).
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P3
- Categoria: conflict
- Severidade: blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 2 (Solução, Referências)
- Evidência: referência atribui "de Matt Pocock, licença MIT" ao material-fonte sem que isso conste na fonte. `owner's words` menciona apenas "Entrevista no estilo grill-me".
- Sugestão: remover `(informado pelo material-fonte)` ou registrar apenas o que consta na fonte.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P4
- Categoria: conflict
- Severidade: blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 2 (Aceite, 2º item) vs Apêndice (5ª decisão pendente)
- Evidência: duas definições conflitantes para "contradição de produto" entre `Aceite` e `Apêndice`. `Aceite` exige "escolher entre duas decisões de produto que se contradizem"; Apêndice define "achado cuja correção exige mudar ou contrariar uma decisão do dono".
- Sugestão: unificar a definição nos Termos, no `Aceite` e em `R4`.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P5
- Categoria: ambiguity
- Severidade: blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 3 (R17)
- Evidência: termo `"etapa 5"` em `R17` não está definido no PRD nem na fonte. `R17 As remoções da etapa 5 ficam fora de escopo.` não tem definição no documento nem respaldo em `owner's words`.
- Sugestão: remover R17 ou nomear explicitamente as remoções e a origem de "etapa 5".
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P6
- Categoria: ambiguity
- Severidade: blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md Apêndice (Riscos e decisões pendentes)
- Evidência: cinco decisões no Apêndice aparecem como `Decisão pendente` com `Premissa:` e `respondida por: dono`, fora de `Solução`/`Regras`. Regras de execução (`/dh:review` por PR vs fim do lote, entrega sequencial vs `main`, versão/tag por PR, modo `(a)` em rodadas) não constam no corpo contratual e estão marcadas como bloqueantes.
- Sugestão: promover as decisões já respondidas para `Solução`/`Aceite`/`Regras` ou mantê-las explicitamente abertas sem premissa contratual oculta.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P7
- Categoria: excess
- Severidade: non-blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 3 (R16)
- Evidência: `R16 Esta entrega é uma PR, sem merge, tag nem release.` sem respaldo na fonte. `owner's words` não impõe essa restrição à entrega deste PRD.
- Sugestão: remover R16 ou deixar a decisão para o questionário do `/dh:auto`.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P8
- Categoria: organization
- Severidade: non-blocking
- Local: docs/prd/PRD-044-automatico-e-versao.md Apêndice (último item)
- Evidência: comportamento de `dh version` (sem `--version`, só o número) está no Apêndice opcional. `Premissa: dh version imprime só o número, sem flag --version.` deveria estar na especificação principal.
- Sugestão: mover para `Solução` ou `Regras`.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

## Rodada 2

## Veredito
- approved
- Achados bloqueantes: 0
- Os 8 achados da rodada 1 (P1 a P8) foram tratados: P1 a P6 e P8 com estado `applied`; P7 com estado `rejected`, não bloqueante.

## Achados

### BLOCKING: P1
- Categoria: gap
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 4 (`## 4. Docs`)
- Resolução: especificou o que muda em cada um dos 13 arquivos e justificou a não alteração de `docs/adr/` e `docs/decisoes/`, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P2
- Categoria: conflict
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 1 (Problema), seção 2 (Aceite) e seção 3 (R16)
- Resolução: removeu "a pedido do dono" da seção 1 e fundamentou `2.3.0` no `ADR-017` (minor para subcomando novo), rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P3
- Categoria: conflict
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 2 (Solução, Referências)
- Resolução: removeu `(informado pelo material-fonte)` e atribuiu à análise lida e aprovada pelo dono, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P4
- Categoria: conflict
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 2 (Termos e Aceite) e seção 3 (R4)
- Resolução: unificou a definição nos Termos, no Aceite e em R4 e removeu a definição divergente do Apêndice, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P5
- Categoria: ambiguity
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 3 (R22)
- Resolução: substituiu `"etapa 5"` pela lista explícita dos itens fora de escopo em R22, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### BLOCKING: P6
- Categoria: ambiguity
- Severidade: blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 2 (Termos) e seção 3 (R17–R20)
- Resolução: promoveu as definições e premissas do Apêndice para Termos e regras explícitas R17–R20, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P7
- Categoria: excess
- Severidade: non-blocking
- Estado: rejected
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 3 (R21)
- Resolução: mantida como R21 pelo autor com justificativa e marcação `(premissa do Coordenador)`, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium

### NON-BLOCKING: P8
- Categoria: organization
- Severidade: non-blocking
- Estado: applied
- Local: docs/prd/PRD-044-automatico-e-versao.md seção 3 (R13)
- Resolução: movido do Apêndice para R13 na seção 3, rodada 2.
- Reportado por: cli:agy/gemini-4-hydrogen-medium
