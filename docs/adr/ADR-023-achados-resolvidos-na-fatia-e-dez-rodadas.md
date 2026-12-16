# ADR-023 · Todo achado se resolve na própria fatia e o limite de rodadas sobe para 10

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-16 |
| Decisor | Daniel Malka (dono), decisão do dono, 2026-12-16 |
| Origem | pedido do dono na sessão de 2026-12-16: achados Critical, Major e Minor resolvidos no mesmo desenvolvimento, sem abrir débito técnico; com isso, subir o limite de revisões para 10 rodadas |
| Reversibilidade | alta: texto de agente, skill, comando e tutorial; sem mudança de código nem de contrato do `dh` |
| Relação | emenda o ADR-009 (o limite de 6 rodadas que ele manteve ao rejeitar a R16 do PRD-031), o ADR-003 (decisões 19 e 23, teto de 6) e o item C43 do inventário do PRD-031 ("Minor e nit ficam no relatório") |

## 1. Contexto

- Fato: até a 1.11.0, `.agents/coordinator.md` item 8 mandava ao escritor só os achados Critical e Major; Minor e nit ficavam no relatório (PRD-031, C43).
- Fato: o limite de build/QA e de revisão de código ou de segurança era 6 rodadas (ADR-003, ADR-009, `coordinator.md` "Limites"); documento, 2.
- Fato: uma rodada era limpa quando nenhum achado bloqueante (Critical ou Major) estava aberto (`coordinator.md`, "Convergência").
- Problema: um Minor que só fica no relatório vira débito técnico silencioso, e o dono prefere resolver tudo na fatia.

## 2. Decisão

- Todo achado de QA ou de revisão que não seja ignorado por regra (Critical, Major, Minor e nit) vai ao escritor e se resolve na própria fatia, sem abrir débito técnico. A severidade continua existindo: Critical e Major bloqueiam, Minor e nit não, mas nenhum fica só no relatório.
- Uma rodada de código é limpa quando não sobra achado aberto de nenhuma severidade, exceto os ignorados por regra (`REVIEW.md`). Antes bastava não haver bloqueante.
- O limite de build/QA e de revisão de código ou de segurança sobe de 6 para 10 rodadas, porque a rodada limpa ficou mais exigente. Documento continua em 2 rodadas.
- Os ciclos de documento (`document-review`) e de `security` seguem terminando na primeira rodada sem achado bloqueante; no `security`, os não bloqueantes também vão ao escritor, sem rodada nova só para eles.
- O nível simples (ADR-020) e a Dúvida no meio do build (ADR-004) mantêm o vocabulário próprio; o limite de ondas do `/dh:plan-loop` (`plan_loop.wave_cap`, 6) é outra chave e não muda.
- Descartada: manter 6 rodadas com a regra nova, porque Minor passa a gastar rodada e o teto esgotaria mais cedo.

## 3. Consequências

- Fica mais fácil: nenhum achado fica esquecido no relatório.
- Fica mais difícil: mais rodadas e mais custo por fatia; o teto de 10 é limite, não meta.
- Textos que mudam no mesmo PR: `AGENTS.md`, `.agents/coordinator.md` (item 8, "Limites", "Convergência", Dúvida), `.agents/reviewer.md`, `.commands/build.md`, `.commands/review.md`, `.commands/auto.md`, `.commands/plan-loop.md`, as skills `code-review`, `incremental-implementation`, `implementation-planning`, `systematic-debugging`, `regression-testing` e `document-review`, `templates/TASK.md`, `docs/tutorial.html`, `docs/tutoriais/templates.*`, `docs/plano-produto.html`, `CHANGELOG.md` (1.12.0) e o roadmap.
- Fica como história, sem edição: PRDs, ADRs e relatórios de revisão anteriores que citam 6 rodadas, e as menções antigas em `evals/` (resultados e `REASON.md` de execuções passadas). O README de `evals/cases/auto-hard-stop-recorded-state/`, o caso `evals/not-run/doc-validator-round-cap/` e a referência rápida de `harness-evaluation` descrevem o limite vigente e foram atualizados.

## 4. Validação

- `go run ./cmd/dh validate .`, `go test ./...` e build sem diferença em `dist/`.
- Busca nos textos vigentes do kit sem "seis rodadas" nem "6 rodadas" como limite de correção e sem "Minor e nit ficam no relatório".
