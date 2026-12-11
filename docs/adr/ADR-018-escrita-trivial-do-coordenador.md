# ADR-018 · Escrita trivial de texto pelo Coordenador

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-05 |
| Decisor | Daniel Malka (dono) |
| Origem | decisão do Malka, 2026-12-05, sobre a proposta do Especialista (`adr-018-proposta.md` v1.0, opção B); cartão 374, prova com login de 2026-12-05 (`tasks/374/evidence/f6/logado-6-relatorio-sessao.txt`, seção 2 e problema 1) |
| Reversibilidade | barata: edição de fonte do kit, sem binário nem hook |
| Relação | substitui em parte o PRD-025 R3 (limite de 5 linhas para o Coordenador, 2026-10-16; emenda datada no PRD-025); não muda o ADR-005, o PRD-027 nem o ADR-009/010; o ADR-015 registra a mudança na R34; superado em parte pelo ADR-020 (2026-12-11) só na cláusula de verificação em PR: texto trivial que entra num PR passa pelo `qa-verifier` cego (com o item 9), sem revisor, selo "verificado"; permissões e limites não mudam, e o "tema de risco da tarefa pequena" do §3 passa a ser os vetos V1 a V9 da skill `triage` |

## 1. Contexto

- Pergunta: o Coordenador pode fazer sozinho uma escrita de texto trivial, ou ela sempre vai a um especialista?
- Fato: no teste com login, cada subagente gastou de 35 a 70 mil tokens para carregar o contexto; a linha do `.gitignore` com o `REVIEW.md` custou cerca de 195 mil e a linha do `AGENTS.md`, cerca de 137 mil.
- Fato: nenhuma trava de runtime impede a sessão principal de escrever. O `guardFile` de `runtime-guard.ts` só age quando o evento tem `agentId`, e o `warn.ts` só avisa. A obrigação de despachar era de prosa: `AGENTS.md`, o Escopo de orquestração de `coordinator.md` e as escritas do `/dh:setup` (`REVIEW.md`, `.gitignore`, linhas de referência no `AGENTS.md`), como estavam até a 0.70.0.

## 2. Opções consideradas

A · exceção só no setup; B · escrita trivial de texto; C · o Coordenador executa a tarefa pequena inteira; manter como está.

## 3. Decisão

- Escolhida: B.
- Escrita trivial de texto: vale só com todas as condições abaixo.
  1. Tipo: texto não executável: documentação (`.md`, `.html`, `.txt`), arquivo de instruções (`AGENTS.md`, `CLAUDE.md`), arquivo de ignore, `CHANGELOG.md` ou cópia literal de um arquivo de `templates/` do kit.
  2. Tamanho: até 3 arquivos e 30 linhas alteradas no total (o maior entre o antigo e o novo). O corpo de uma cópia literal de template não conta; o que se acrescenta a ela conta. Arquivo novo vale dentro do limite.
  3. Tema: nenhum tema de risco da tarefa pequena (contrato público, migração, segurança, dados, concorrência, comportamento crítico em tempo de execução, caminho crítico do `review_guide`). O Coordenador não lê o `review_guide` (`coordinator.md`, Escopo de orquestração): essa parte é conferida pelo `qa-verifier` no item 9 quando a escrita entra num PR; fora de PR não há a conferência de caminho crítico do item 9; na dúvida, especialista.
  4. Não é documento de contrato (PRD, TASK, ADR, `PLAN.md`).
  5. Na dúvida, especialista.
- Continuam sempre com um especialista: código, testes, scripts, CI, manifestos e lockfiles, configuração executável (hooks, settings) e, quando o projeto é o próprio DH, os ativos do kit (`.agents/`, `.commands/`, `.skills/`, `templates/`, `adapters/`).
- Verificação: depois da escrita, o Coordenador roda uma checagem determinística barata (`git diff --stat`, `git check-ignore`, `grep -c`, `test -f`) e a registra como `checagem do Coordenador`, nunca como `verified`. Se a escrita entra num PR, o gate, o `qa-verifier`, a revisão e a conferência de caminho crítico continuam obrigatórios, sem mudança.
- Mudar uma regra inegociável do `AGENTS.md` da raiz do DH (ADR-015) nunca é escrita trivial: exige a decisão do dono e o registro no ADR-015 e no CHANGELOG, como antes.
- O `REVIEW.md` do `/dh:setup` é exceção à leitura: o Coordenador o copia com `cp` de `templates/REVIEW.md` e confere com `cmp` que a cópia é literal, sem ler o conteúdo; qualquer ajuste ao conteúdo vai a um especialista.
- Sem mudança: a trava de despacho (RISK-001), a trava dos registros protegidos (`MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `FACTS.md`), a trava de commit e a de `gh`/`push`.
- O aviso do mod não muda (decisão do Malka): `warn.ts`, `WARN_LINES` (5) e o texto "Despache um builder" ficam como estão.
- Descartadas: A, porque o atrito volta fora do setup; C, porque leva código ao Coordenador, reverte o PRD-025 e exige mudar hooks.

## 4. Consequências

- Fica mais fácil: as escritas do `/dh:setup` (`REVIEW.md`, a linha `.worktrees/` do `.gitignore`, as linhas de referência no `AGENTS.md`) e as escritas curtas de documentação não despacham `builder`.
- Fica mais difícil: o aviso do mod continua em 5 linhas e aparece numa escrita trivial que a regra permite (acima de 5 linhas ou arquivo novo, fora do harness dir). É só aviso, nunca nega.
- Dívida assumida: o limite de 30 linhas é escolha, não medida; revisar com o uso.
- Fora deste ADR: a medição do custo fixo por subagente (35 a 70 mil tokens) vai para o cartão 378.
- Contratos afetados: nenhum do contrato 1.0 (ADR-017); só texto de agente, comando, skill e documentação.
- Documentos onde a regra mora em prosa (a lista para reverter este ADR ou rodar um `drift-report` contra ele):
  - `AGENTS.md:35`: a regra de escrita do Coordenador, que passa do limite de 5 linhas à escrita trivial de texto.
  - `.agents/coordinator.md:48`: o especialista recebe toda escrita além da do Coordenador e da escrita trivial; e a exceção de leitura do `REVIEW.md` do setup.
  - `.agents/coordinator.md:49`: a definição da escrita trivial (as quatro condições, o que fica com especialista, a checagem do Coordenador).
  - `.agents/coordinator.md:61`: o item 3 do Procedimento faz direto a escrita trivial, não mais a pequena correção.
  - `.agents/coordinator.md:76`: a escrita trivial dispensa o `builder`, não a verificação nem a conferência do item 9.
  - `.commands/setup.md:18`, `:20`, `:24`, `:30`, `:32` e `:38`: o Coordenador escreve o `REVIEW.md` (cópia conferida com `cmp`), a linha `.worktrees/` do `.gitignore` e as três linhas de referência no arquivo de instruções.
  - `.skills/project-onboarding/SKILL.md:67`, `:114`, `:136`, `:156`: o mesmo, no procedimento da skill.
  - `docs/tutorial.html:652`: a descrição do limite para quem usa o kit.
  - `docs/prd/PRD-025-coordinator-orchestrates.md`, R3 e R10: emenda datada com a regra e as conferências novas.
  - `docs/adr/ADR-015-classificacao-das-regras.md`, R34: o registro da mudança de regra.

## 5. Validação

- Prova: repetir o roteiro com login do F6 (`/dh:setup` em repositório novo) e ver zero despachos de `builder` no setup, com `REVIEW.md`, `.gitignore` e a linha do `AGENTS.md` presentes e o `git check-ignore` passando.
- Sinal de falha: o Coordenador escreve código ou ativo do kit dizendo "trivial"; um revisor ou o QA acha uma escrita trivial que mudou comportamento.

## 6. Revisar quando

- Aparecer um incidente no `RISKS.md` causado por uma escrita trivial.
- O custo fixo por subagente cair de forma que o despacho volte a ser barato (cartão 378).
