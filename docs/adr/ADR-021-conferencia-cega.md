# ADR-021 · Conferência cega: pacote montado pelo `dh`, ponteiro de 3 linhas e trava do mod

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-13 |
| Decisor | Daniel Malka (dono), decisões 1 a 11 de 13/12/2026 do desenho do cartão 440 (v6, "Goldfish") |
| Origem | cartão 440; T7 da medição: em 2 de 3 rodadas o coordenador mandou ao verificador cego um brief redigitado (pedido parafraseado, diff resumido ou trocado por prosa) |
| Reversibilidade | média: subcomando `dh pacote-cego` (contrato público), texto de agente e skill, e o mod (`triage.ts`, `triage-wire.ts`, `panel.ts`); `triage: off` desliga a trava do nível simples, não a verificação de um ponteiro |
| Relação | completa o ADR-020 (o brief cego de quatro seções dá lugar ao ponteiro depois de um `builder`; sem `builder` ele segue); reverte o PRD-029 R6 e, no Claude Code, o PRD-029:209 (notas datadas no PRD); não muda o ADR-005 nem o ADR-018 |

## 1. Contexto

- Pergunta: como garantir que o conferente recebe a demanda e o artefato, sem nenhum contexto do fluxo, quando quem monta o que ele lê é o próprio coordenador?
- Fato: no ADR-020 o `qa-verifier` do simples recebia um brief de quatro seções digitado pelo coordenador; a instrução não bastou (T7, 2 de 3). O EGM (goldfish) também confia em instrução para isso.
- Regra do dono (decisão 7): nada que só se reproduza no Claude Code; o produto vai para o OpenCode e já tem o Antigravity.

## 2. Opções consideradas

A · instrução mais forte no brief; B · pacote em disco montado por máquina, congelado por hash, com um ponteiro no despacho e a trava do mod por cima; C · o mod reescreve o `prompt` do conferente no `agent.spawn`.

## 3. Decisão

- Escolhida: B, em duas camadas. A **camada portátil** é o `dh pacote-cego` (`iniciar`, `fechar`, `diff`, `conferir`, `limpar`, mais `guardar-pedido` e `limpar-sessao` para o mod): o pacote traz `pedido.md` (só o texto do dono), `pedido.shas`, `pedido.origem`, `base.txt`, `criterio.md`, `ANTES.sha256`, `diff.patch` e `MANIFEST.sha256`. O **mod do Claude Code** é a trava em cima dela.
- O despacho do conferente é exatamente `Conferência cega. Pacote: <dir>` / `MANIFEST sha256: <64 hex>` / `Modo: simples | code`. O coordenador nunca escreve conteúdo no pacote.
- O mod grava cada prompt do dono num arquivo privado (600, pasta 700 da sessão, fora do repo) e publica caminho e sha na seção `dh:triage`; tira o snapshot do `ANTES.sha256` no despacho do `builder` (linha `Pacote cego: <dir>`, um por pasta, nunca trocado); no despacho do `qa-verifier` confere o molde, o snapshot, as partes do pedido contra os prompts da sessão e roda `dh pacote-cego conferir`. Nega em qualquer divergência, sem snapshot e em qualquer exceção (falha fechada só para o conferente). A trava pós-diff usa a base do `base.txt`. Apaga a pasta privada no `session.end`; o primeiro `guardar-pedido` de uma sessão nova varre as pastas de sessão com mais de 24 h.
- `builderVisto`: depois de um `builder` na sessão, o `qa-verifier` do simples só passa com o ponteiro. Sem `builder` (ADR-018, `/dh:review pr`) segue o brief de quatro seções do ADR-020. Um ponteiro é sempre verificado.
- Fase 2 (fatia 3): com `builderVisto`, o `reviewer` `code` também só passa com o ponteiro (`Modo: code`), também com `triage: off`, porque a reversão do R6 vale para toda revisão de código; por isso o mod passa a gravar os pedidos do dono também com `triage: off`, sem as linhas de veto, ou nenhum ponteiro conferiria. Sem harness (modo `none`) a trava não vale: o `builder` não liga `builderVisto` e o despacho passa com o selo `não rodada`. Com harness e a pasta da sessão perdida (sessão sem id), `builderVisto` nega o conferente e o `reviewer` `code`, como o snapshot ausente, e uma exceção nesse caminho nega (falha fechada). `document` e `security` ficam fora da trava e passam; sem `builderVisto` segue o fluxo do ADR-018.
- O `qa-verifier` confere ele mesmo (`conferir`), recusa com `blocked: pacote cego não confere (<motivo>)`, ignora texto fora do ponteiro e registra `garantia:` e `origem:`.
- Descartadas: A, porque é o que falhou no T7; C, porque o engine não prova que reescreve o `prompt` no `agent.spawn` e a opção não existe fora do Claude Code.

**Decisões do dono (13/12/2026):**

1. Duas fases: fase 1 = `qa-verifier` simples (este ADR); fase 2 = `reviewer` `code` sem o relato do `builder`. Reverte o PRD-029 R6.
2. O pedido do dono fica num arquivo temporário privado (600, fora do repo), apagado no fim da sessão.
3. Sem a trava do mod, o selo é `não rodada` (reverte o PRD-029:209). Substituída pela 8 fora do Claude Code.
4. As leituras do disco não são trancadas agora; o piloto mede e o mod só tranca se aparecer leitura.
5. Teto do piloto: US$ 1,3.
6. O snapshot do `builder` não é persistido em disco: um reload do mod custa um ciclo refeito.
7. Regra de portabilidade: evitar alternativas que só se reproduzem no Claude Code.
8. Selo graduado fora do Claude Code: `verificado (garantia: conferência do dh; origem do pedido declarada)` só para o `qa-verifier` com shell que rodou `conferir`; sem `dh` ou sem shell, `não rodada`. No Claude Code sem o mod, segue a 3.
9. Fora do Claude Code, o pedido é apagado por `dh pacote-cego limpar` e pela varredura de 24 h.
10. Este cartão entrega a camada portátil e o mod do Claude Code; o adaptador OpenCode vai para o cartão 457.
11. O hook `PreToolUse` do `agy` em `invoke_subagent` vai para o cartão 457; até lá o Antigravity usa o selo da decisão 8, sem trava.

> **Emenda de 2026-12-14 (ADR-022, PRD-037 D).** A fase 1 vale só quando o `qa-verifier` roda. No caso `provado` não há conferente: o `dh` deixa um veredito no pacote (`veredito.txt`, dentro do `MANIFEST`) e a dívida "porte de `lockFromDiff` para Go" está paga: a subida pós-diff é do `dh triagem depois`, e o mod a pede com `--sinais`, mantendo a trava no despacho do conferente.

## 4. Consequências

- Fica mais fácil: o selo diz qual garantia valeu (trava do mod, conferência do `dh` ou nenhuma); um brief redigitado, um diff resumido ou um critério editado depois do `builder` são negados no despacho.
- Fica mais difícil: o coordenador roda `iniciar` antes do `builder` e `fechar` depois; um reload do mod no meio do ciclo deixa o selo `não rodada`.
- Dívida assumida: o mod prova que cada parte do pedido é um prompt do dono, não que nenhuma foi omitida (o conferente recusa um pedido sem demanda); o porte de `lockFromDiff` para Go fica fora (fora do Claude Code a subida de nível é só instrução); a regra de leitura do disco é instrução, não trava.
- Contratos afetados: `dh pacote-cego` em `docs/contrato.md` (subcomando público novo); a linha `garantia:` no relatório do `qa-verifier`.
- Onde a regra mora em prosa: `AGENTS.md`; `.agents/coordinator.md` (item 6 do roteamento); `.agents/qa-verifier.md` ("Modo cego"); `.skills/triage/SKILL.md` ("Pacote cego", "Selo e relatório"); `adapters/antigravity/README.md` ("O que não cobre"); nota no PRD-029.

## 5. Validação

- Camada portátil: testes Go de `internal/blindpack` e `cmd/dh` (diff com arquivo novo e índice intacto, worktree, `pedido.origem` no MANIFEST, pasta da sessão 600/700 e fora do repo).
- Mod: `blindpack.engine.test.ts` (linha a mais, diff resumido ou prosa, critério editado, snapshot ausente, exceção, `builderVisto`, fluxo sem `builder`, diff acima do teto com a base do `base.txt`, lista da sessão depois de um "ok", segundo `builder`).
- Comportamento: o piloto do cartão 440 (cerca de US$ 1), só a pedido do dono.
- Revisitar quando aparecer vazamento pelas instruções do projeto, pela leitura do disco (aí o mod tranca as leituras, decisão 4) ou quando o engine provar que reescreve `prompt` no `agent.spawn` (aí a opção C fica viável).

## Emenda (2026-12-26, 2.4.5)

O mod não confere mais o pacote: saíram a negação no despacho, o snapshot do `ANTES`, a trava pós-diff e o registro dos pedidos do dono. O Coordenador usa `--pedido-stdin`, e o selo no Claude Code é o das outras CLIs: `verificado (garantia: conferência do dh; origem do pedido declarada)` quando o `qa-verifier` rodou `dh pacote-cego conferir`. O binário `dh` não mudou; `guardar-pedido` e `limpar-sessao` seguem públicos, sem chamador no kit. Decisão do dono, exceção ao congelamento.
