# Revisão: ADR-019

| Campo | Valor |
|---|---|
| Documento | docs/adr/ADR-019-adapter-antigravity.md |
| Fonte | Pedido e decisões do dono (estudo `tasks/T-910/estudo-agy.md` no harness dir) e `docs/prd/PRD-036-adapter-antigravity.md` |
| Rodada | 2 de 2 (mais a conferência da emenda, sem rodada nova) |
| Veredito | approved (rodada 2); emenda conferida pelo Coordenador, o dono decide no PR |
| Atualizado | 2026-12-07 |

## Compreensão

- O que o documento propõe: escolher a opção A, um adapter `antigravity` gerado pelo `dh build` em `dist/antigravity/dev-harness`, experimental (ADR-017). Traduz `model` e `tools`, limita `invoke_subagent` ao `coordinator`, não leva hooks nem binário `dh` e é instalado por cópia para `<projeto>/.agents/plugins/dev-harness`.
- Como o sistema atual funciona, segundo o documento: o `agy plugin install` do pacote do Claude Code descarta os 13 agentes por causa do `model`, perde as travas do mod sem aviso e avisa tamanho em duas skills; no escopo global o `agy` exclui os agentes por orçamento de contexto.
- Seções não parafraseadas: nenhuma.
- Seção de documentação: presente na seção 6, nomeando `README.md`, `docs/contrato.md` §5, `CHANGELOG.md`, `adapters/antigravity/README.md` e `AGENTS.md` (sem mudança).

## Achados

- **P1** [applied] [gap] [blocking] O fato 8 (`external-clis` 25713 bytes e `project-onboarding` 27180 bytes acima de 24000) não aparecia nas consequências nem na validação.
  - Local: §4 e §5
  - Resolução: §4 registra a divisão das duas skills nas fontes e §5 exige "nenhum aviso de tamanho no `agy plugin validate`", rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P2** [applied] [gap] [blocking] Os nomes de ferramenta do Claude em `tools:` e `--agent` com `--model gemini-pro-orchestrator-neon` apareciam como decididos, mas eram hipóteses.
  - Local: §3 linha 33, §4 linha 49
  - Resolução: §1 marca as hipóteses (a) e (b) e §5 traz a verificação de cada uma, com a saída se falharem, rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P3** [applied] [gap] [blocking] Faltava a seção de documentação afetada (`README.md` listava só `claude-code/` e `generic/`).
  - Local: documento inteiro (seção ausente)
  - Resolução: seção 6 "Documentação afetada" acrescentada, rodada 2.
  - Reportado por: claude (document-validator, opus)
- **P4** [pending] [organization] [non-blocking] A seção 6 cita `README.md:104-105`; as linhas certas são `:103,105`.
  - Local: §6
  - Sugestão: trocar por `README.md:103,105`.
  - Reportado por: claude (document-validator, opus)
- **P5** [pending] [excess] [non-blocking] Dividir `external-clis` e `project-onboarding` nas fontes não estava no plano do dono; é consequência legítima do fato 8 (limite de 24000 bytes).
  - Local: §4
  - Resolução: mantido, por decisão do plano aprovado; o dono vê no PR.
  - Reportado por: claude (document-validator, opus)
- **P6** [applied] [conflict] [blocking] Trecho do §3 desatualizado diante do teste real (T-912).
  - Local: §3, linha 36 (trava de despacho e tabela de `tools`)
  - Evidência: apontado na conferência da emenda (despacho do Coordenador); o texto agora diz que as `tools` saem traduzidas só para nomes que existem no `agy` e que os leitores ficam com `read_file` e `send_message`, de acordo com a tabela do §5.
  - Resolução: corrigido e conferido pelo Coordenador por `grep`, sem nova rodada de validação.
  - Reportado por: claude (document-validator, opus)

## Revisor externo

- `cli:agy/gemini-3.8-flash-high` (`reviewers.document` do `project.yaml`): `not-run`, motivo `model_unavailable` (o slug não aparece em `agy models` em 2026-12-07; checagem do Coordenador). O dono foi avisado. A validação do ADR ficou só com o `document-validator` (opus).

## Não levantado

- Rodada 1 (`tasks/T-910/reports/validator-adr-1.md`): `changes required`, 3 bloqueantes (P1 a P3).
- Rodada 2 (`validator-r2.md`): `approved`, 0 bloqueantes, P1 a P3 `applied`; P4 e P5 novos e não bloqueantes, ainda abertos.
- A emenda posterior (P6, bloqueante) foi corrigida e conferida pelo Coordenador por `grep`, sem nova rodada: o limite de duas rodadas de validação de documento já estava usado. O dono decide no PR.
- Os validadores são somente leitura e não gravam este arquivo; o `docs-guide` o escreveu na entrega.
