# Revisão: PRD-036

| Campo | Valor |
|---|---|
| Documento | docs/prd/PRD-036-adapter-antigravity.md |
| Fonte | Pedido e decisões do dono (estudo `tasks/T-910/estudo-agy.md` no harness dir, 2026-12-07) |
| Rodada | 2 de 2 (mais a conferência da emenda, sem rodada nova) |
| Veredito | approved (rodada 2); emenda conferida pelo Coordenador, o dono decide no PR |
| Atualizado | 2026-12-07 |

## Compreensão

- O que o documento propõe: o `dh build` passa a gerar também `dist/antigravity/dev-harness/`, um plugin do Antigravity CLI com os 13 agentes traduzidos, instalado por cópia em `<projeto>/.agents/plugins/dev-harness`. A única trava é `invoke_subagent` só no `coordinator`; não há hooks nem mod. Um teste real (R12) prova o adapter antes de ele ser declarado pronto.
- Como o sistema atual funciona, segundo o documento: o pacote do Claude Code instalado no `agy` perde os 13 agentes por causa do `model`, avisa tamanho em duas skills e perde as travas do mod sem aviso. Ferramentas como `grep_search` e `list_dir` não existem no `agy`.
- Seções não parafraseadas: nenhuma.
- Seção de documentação: presente na seção 4, nomeando README do adapter, CHANGELOG, `docs/contrato.md` §5, `docs/tutorial.html`, `docs/adr/` e `AGENTS.md` (sem mudança).

## Achados

- **P1** [applied] [conflict] §2 e R10 diziam "nenhuma trava", mas R6 cria a trava de despacho por configuração.
  - Local: §2, R10
  - Resolução: R10 passou a "sem hooks nem mod; a única restrição é `invoke_subagent` só no `coordinator` (R6)", rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P2** [applied] [conflict] R12 item 1 exigia `gemini-pro-orchestrator-neon` sem a reserva que o pedido do dono admite.
  - Local: R12 item 1 e a regra de falha
  - Resolução: o item aceita `gemini-4-neon-high` e anota o modelo usado, rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P3** [applied] [weak criterion] [non-blocking] R12 item 4 só anota, mas entrava na regra de falha.
  - Local: R12
  - Resolução: o item 4 saiu da regra de falha, rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P4** [applied] [ambiguity] [non-blocking] A checagem do app desktop não tinha regra, e R13 proíbe o `agy` fora de R12.
  - Local: Fora de escopo, R13
  - Resolução: a checagem fica pendente, fora de R12 (R13), rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P5** [applied] [excess] [non-blocking] R9 (sem binário `dh`) não vinha da fonte e não dizia quais dos 5 binários.
  - Local: R9
  - Resolução: R9 mantida e ancorada no custo de cerca de 19 MB, com o README dizendo como usar o `dh`; aceita pelo validador na rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P6** [applied] [organization] [non-blocking] `internal/build/` é código, não documentação.
  - Local: §4
  - Resolução: §4 separa "Código, não doc" e diz que o `AGENTS.md` fica igual, rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P7** [applied] [conflict] [blocking] Afirmação sobre ferramentas do `agy` desatualizada diante do teste real (T-912).
  - Local: §1, linha 23
  - Evidência: apontado na conferência da emenda (despacho do Coordenador); a linha agora registra as ferramentas medidas e os nomes inexistentes (`grep_search`, `find_by_name`, `list_dir`, `read_url_content`).
  - Resolução: corrigido e conferido pelo Coordenador por `grep`, sem nova rodada de validação.
  - Reportado por: claude (document-validator, opus)
- **P8** [applied] [non-blocking] Achado não bloqueante da conferência da emenda. O despacho não nomeia o local nem o texto; registrado aqui por identificador, para o dono conferir no PR.
  - Resolução: conferido pelo Coordenador por `grep`, sem nova rodada.
  - Reportado por: claude (document-validator, opus)

## Revisor externo

- `cli:agy/gemini-3.8-flash-high` (`reviewers.document` do `project.yaml`): `not-run`, motivo `model_unavailable` (o slug não aparece em `agy models` em 2026-12-07; checagem do Coordenador). O dono foi avisado. A validação do PRD ficou só com o `document-validator` (opus).

## Não levantado

- Rodada 1 (`tasks/T-910/reports/validator-prd-1.md`): `changes required`, 2 bloqueantes (P1, P2), 4 não bloqueantes (P3 a P6).
- Rodada 2 (`validator-r2.md`): `approved`, 0 bloqueantes, P1 a P6 `applied`; compreensão conferida pelo Coordenador contra o pedido do dono.
- A emenda posterior (P7, bloqueante, e P8, não bloqueante) foi corrigida e conferida pelo Coordenador por `grep`, sem nova rodada: o limite de duas rodadas de validação de documento já estava usado. O dono decide no PR.
- Os validadores são somente leitura e não gravam este arquivo; o `docs-guide` o escreveu na entrega.
