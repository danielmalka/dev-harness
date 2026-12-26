# ADR-022 · QA por comando no nível simples: selo `provado`, travas pós-diff no `dh`

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-14 |
| Decisor | Daniel Malka (dono), decisões 1, 2 e 5 de 14/12/2026 do brief de custo da sessão principal e as cinco confirmações de 14/12/2026 listadas em §3 |
| Origem | PRD-037, fatia D (`docs/prd/PRD-037-custo-da-sessao-principal.md`); `<harness dir>/pdocs/brief-custo-coordenador-2026-12-14.md`, "Fatia D" |
| Reversibilidade | média: prosa de agente e skill, o subcomando experimental da fatia C, o porte das travas para Go e o leitor do `evals/ab-impact`; sem o critério com `prova:` o caminho novo nunca dispara e o fluxo do ADR-021 segue intacto |
| Relação | emenda o ADR-020 §3 (simples = `builder` + `qa-verifier` cego; V5 só o `qa-verifier` lê) e o ADR-021 (fase 1; a dívida "porte de `lockFromDiff` para Go fica fora"); depende das fatias B (critério como lista fechada) e C (chamada pós-`builder` do `dh`); não muda o ADR-018 nem o contrato 1.0 |

## 1. Contexto

- Pergunta: num pedido simples cujo critério inteiro é provado por comando de gate, quem confere a entrega, e onde rodam as travas que hoje só rodam no despacho do `qa-verifier`?
- Fato: o `qa-verifier` responde por 12,7% do custo medido e, no simples, só confere o que o gate já prova quando todo item é observável por comando (brief, "Problema").
- Fato: a subida pós-diff roda só no mod, no `agent.spawn` do conferente: `rises` em `adapters/claude-code/plugin/hooks/lib/triage-wire.ts:89`, chamada de `triageSpawn` (`:102`) em `:129` e `:138`; `lockFromDiff` e as listas de veto estão em `adapters/claude-code/plugin/hooks/lib/triage.ts:159-183`. Sem despacho do `qa-verifier`, nenhuma trava roda.
- Fato: o V5 (caminho crítico) não está em `lockFromDiff`; só o `qa-verifier` lê o `review_guide` da revisão base (`.agents/qa-verifier.md:64-65`; `.skills/triage/SKILL.md:48`; `.agents/coordinator.md:48`, que exclui o guia da leitura do Coordenador).
- Fato: o `dh` já congela o critério antes do `builder` (`criterio.md` em `ANTES.sha256`, `internal/blindpack/blindpack.go:38-39`) e já conta arquivos e linhas no `fechar` (`cmd/dh/pacote_cego.go:53-57`), mas não lê vetos nem roda gate.
- Regra: portabilidade (`AGENTS.md`, última linha): o kit roda no Antigravity e vai para o OpenCode; nada que só se reproduza no Claude Code.

## 2. Opções consideradas

| Dimensão | A · travas no `dh`, prova por comando declarada no critério | B · manter o mod como única trava e dispensar o QA só no Claude Code | C · manter como está |
|---|---|---|---|
| Complexidade | porte de `lockFromDiff` e de um leitor de V5 para Go; uma marca `prova:` por item | o mod passaria a disparar a trava em outro evento (fim do `builder`) | nenhuma |
| Custo de operar | economiza 1 despacho por simples elegível | economiza só no Claude Code | 1 `qa-verifier` por simples |
| Portabilidade | igual nas três CLIs | quebra a regra de portabilidade | igual |
| Garantia | mais fraca que `verificado`: ninguém confere que o teste prova o item | idem, e só onde há mod | a atual |

## 3. Decisão

- Escolhida: A.
- **Dois selos que nunca se confundem.** `verificado` é conferência por agente (o `qa-verifier` cego do ADR-021); `provado` é prova por comando, sem agente conferente. Nenhum relatório traz os dois; `provado` nunca vira `verificado` nem `verificado e revisado`. O estado do relatório continua `verified`, com `nível: simples` e `selo: provado`: não há estado novo, porque a lista de estados é contrato da 1.0.
- **Quando o `qa-verifier` é dispensado** (decisão 2 do dono), só com as quatro condições, todas lidas pelo `dh` na chamada pós-`builder` da fatia C:
  1. A linha de triagem diz `SIMPLES` e não é forçada pelo dono (um "simples" forçado tem veto aceito por definição).
  2. Todo item do `criterio.md` congelado traz `prova: <chave>`, e cada chave é um comando não nulo de `commands:` do `project.yaml`. Um item sem `prova:`, com chave desconhecida ou nula, não é coberto.
  3. Todos os comandos citados saem com código 0 na árvore depois do `builder`.
  4. O diff não acusa tamanho (3 arquivos e 40 linhas de produção; 2 e 40 de texto), veto de caminho ou de palavra (V1, V2, V3, V4, V8) nem caminho crítico (V5), nem toca o `project.yaml` ou o `review_guide`. V6 (chamadores), V7 (entrada malformada) e V9 ("completo" do dono) são vetos do pedido, julgados na triagem antes do `builder`: a condição 1 os cobre, porque uma linha `SIMPLES` não forçada já passou por eles, e o `dh` não os procura no diff.
- **Qualquer falha volta ao fluxo atual**: 1 `qa-verifier` cego pelo ponteiro do ADR-021, com as regras de devolução do ADR-020. Gate vermelho também volta ao fluxo atual (decisão 2), não direto ao `builder`.
- **Quem julga a cobertura.** O Coordenador escreve `prova:` ao gravar o critério, antes do `builder`; o `ANTES.sha256` congela a marca, e o `builder` não a altera. O `dh` só confere a forma (marca presente, chave válida, saída 0); não julga se o comando prova o item.
- **Travas na camada portátil** (decisão do dono): a leitura de tamanho e de vetos passa a ser Go, fonte única; o mod deixa de ter cópia própria das listas e pede os sinais ao `dh` em modo somente leitura. A cópia TS (`lockFromDiff`, `PATH_VETOES`, `WORD_VETOES`, `diffSignals`) sai no mesmo PR (premissa de limpeza). Desde a 2.4.5 o mod não trava o despacho do conferente nem pede os sinais: o Coordenador lê a subida no `dh triagem depois` (emenda de 2026-12-26).
- **V5 no `dh`.** O `dh` lê a chave `review_guide` e o guia da revisão base (`git show <base>:<caminho>`), nunca da árvore de trabalho, com as checagens de caminho do PRD-026 R23 e R24 (relativo, sem `..`, sem absoluto; blob que não é arquivo comum é inválido). Casa os globs de "Caminhos críticos" com os arquivos do diff por pathspec `:(glob)` do próprio git, sem dependência nova. A saída é só `caminho crítico tocado: sim (<glob>)` ou `não`: o Coordenador nunca lê o texto do guia (`coordinator.md:48` fica). Chave ausente = `não` (sem guia não há parada, como manda o `REVIEW.md`), **salvo** se a base tem um `REVIEW.md` (emenda da 1.10.1: guia existente sem a chave `review_guide` é V5 `não verificado`, sem dispensa `provado`); chave presente e guia ilegível ou inválido = falha = fluxo atual.
- **Merge do simples `provado`.** O item 9 de `coordinator.md` (antes de qualquer merge, um `qa-verifier` lê os caminhos críticos) é atendido pelo mesmo leitor do `dh` sobre a lista de arquivos do PR. Nos demais níveis o item 9 não muda.
- **Registro.** O `dh` grava o veredito da prova no pacote (dentro do `MANIFEST.sha256`); a chamada de fim da fatia C só escreve `provado` na coluna "resultado do verificador" do `TRIAGE.md` lendo esse veredito. As 12 colunas não mudam.
- **Fora do caminho novo:** o texto trivial do ADR-018 (sem `builder`, sem pacote), `triage: off` e o modo `none` (sem harness não há `TRIAGE.md` nem pacote): seguem o fluxo atual.
- Descartadas: B, porque só se reproduz no Claude Code e deixa OpenCode e Antigravity sem trava, contra a regra de portabilidade; C, porque mantém um despacho que, no caso elegível, só repete o gate. Também descartado: deixar o Coordenador julgar a cobertura depois do `builder`, porque a checagem do Coordenador nunca conta como prova (ADR-018) e o julgamento tardio vê o diff.
- Preferência declarada: o nome `provado` é escolha do dono (decisão 1).

**Decisões do dono (14/12/2026), confirmando a forma proposta acima:**

1. Cada item do critério traz `prova: <chave do project.yaml>`, congelada antes do `builder`.
2. O estado do relatório continua `verified`, com `selo: provado`.
3. Um "simples" forçado pelo dono nunca recebe `provado`.
4. No caso `provado`, o `dh` faz a conferência de caminho crítico antes do merge (item 9).
5. A cópia TS das travas sai do mod, que pede os sinais ao `dh`.

## 4. Consequências

- Fica mais fácil: o simples elegível custa 1 despacho; as travas de tamanho, veto e V5 valem igual nas três CLIs; o V5 deixa de depender de um agente lembrar de ler o guia.
- Fica mais difícil: `provado` é mais fraco que `verificado`. Ninguém confere que o teste prova o item; um `builder` que enfraquece ou apaga uma asserção passa no gate. É o custo aceito do selo, e é por isso que ele nunca se chama `verificado`.
- Dívida assumida: a marca `prova:` aponta para um comando inteiro (`test`), não para um teste nomeado, porque um seletor de teste não é portável entre stacks; o porte das travas muda o mod e exige `claude plugin test`.
- Contratos afetados: o formato do item do critério (fatia B) ganha `prova: <chave>`; a saída da chamada pós-`builder` (fatia C, experimental) ganha vetos, V5, resultado do gate e elegibilidade; a coluna "resultado do verificador" do `TRIAGE.md` ganha o valor `provado`.
- Mudam no mesmo PR:
  - `AGENTS.md:22` (verificação por nível: simples = 1 `builder` mais 1 `qa-verifier` cego, ou `provado` nas quatro condições), `:23` (conferência cega: fase 1 só quando o `qa-verifier` roda), `:25` (selo da conferência: `provado` não é selo de conferência) e `:40` (a checagem do Coordenador continua sem contar; o veredito gravado pelo `dh` conta para `provado`, nunca para `verificado`).
  - `.agents/coordinator.md` `:48` (item 9 pelo `dh` no `provado`), `:73` (item 9), `:76`, `:80`, `:116` e `:156` (seção "Casos de prova", "recuse `verified` com QA `not-run`": no `provado` a matriz é a do gate). O teto de 165 linhas (`internal/kit/triage_levels_test.go:29`) tem folga de 8 hoje (157), dividida com a fatia A: o detalhe vai para a skill.
  - `.agents/coordinator.md:49` não muda: a escrita trivial de texto do ADR-018 não tem `builder`, `criterio.md` congelado nem pacote, então fica fora do caminho novo (§3) e segue com o `qa-verifier` cego e o item 9 quando entra num PR.
  - `.commands/build.md:15` (nível simples: 1 `qa-verifier` cego, ou `provado` nas quatro condições deste ADR, com a chamada pós-`builder` do `dh`). Dos comandos que o ADR-020 §4 cita, `.commands/plan.md:15`, `discover.md:15`, `document.md:17` e `auto.md:15` só roteiam o simples para `/dh:build` e não citam o conferente: não mudam. Nenhuma outra linha de `.commands/` fica obsoleta (grep por `qa-verifier` e `verificado`): `build.md:28` e `refactor.md:27` ("nunca verificado" com checagem `failed` ou `not-run`) continuam valendo, porque gate vermelho volta ao fluxo atual.
  - `.skills/triage/SKILL.md` `:20`, `:27`, `:48`, `:66`, `:142-146` e "Subida pós-diff" (`:158-162`, hoje "o mod confere").
  - `docs/glossario.md` §7 e `internal/kit/rotulos_test.go:39`: linha nova para `provado`, lida por `evals/ab-impact/scripts/trace.go`.
  - `evals/ab-impact/scripts/trace.go:181-190` (`sealOf` não reconhece `provado`) e `evals/ab-impact/scripts/route.go:54-66` (`routeByDelegation` devolve vazio para `builder` sem `qa-verifier`, e `route` marcaria divergência); `auditBrief` (definido em `evals/ab-impact/scripts/triage_log.go:73-81`, chamado por `scoreRoute` em `route.go`) não tem brief para auditar no `provado`: o runner o pula quando o `TRIAGE.md` diz `provado` e não há `qa-verifier` no traço.
  - `CHANGELOG.md` (1.10.0) e as notas de emenda no ADR-020 §3 e no ADR-021 (fase 1).

## 5. Validação

- Testes Go da fatia D (status: `not-run`, este ADR não executa nada): um teste por condição que falha (item sem `prova:`, chave nula, comando com saída 1, diff acima do teto, cada veto de caminho e de palavra, glob crítico casado, guia com `..`, guia ilegível na base, `project.yaml` no diff, simples forçado) devolve "fluxo atual"; o caso com as quatro condições devolve `provado`; o guia é lido da base, não da árvore.
- Paridade: os casos de `blindpack.engine.test.ts` sobre a subida pós-diff passam com o mod pedindo os sinais ao `dh`.
- `go test ./...`, `go run ./cmd/dh validate .`, build sem diferença em `dist/`, `claude plugin test dist/claude-code/dev-harness` (toca `hooks/`), clone limpo (toca `cmd/` e `internal/`).
- Comportamento: a rodada A/B autorizada depois da fatia D (decisão 6 do dono): 8 casos, 3 rodadas, teto de US$ 40 para a eval inteira com o juiz, `-reuse-from` se houver resultados da 1.6.0; roda só quando o dono mandar.
- Sinal de falha: um `provado` com defeito que o `qa-verifier` pegaria, ou `reaberto` no `TRIAGE.md` em linha `provado` acima da taxa das linhas `verificado`.

## 6. Revisar quando

- A taxa de `reaberto` das linhas `provado` passar da das linhas `verificado` em 30 pedidos simples.
- Aparecer um `builder` que enfraqueceu um teste para fechar o gate (aí entra conferência de linhas removidas em teste, ou `prova:` com teste nomeado).
- O item 9 pelo `dh` se provar estável o bastante para valer também fora do `provado`.

## 7. Referências

- `docs/adr/ADR-020-roteamento-por-nivel.md` §3; `docs/adr/ADR-021-conferencia-cega.md` §3 e §4 (dívida do porte).
- `docs/prd/PRD-037-custo-da-sessao-principal.md` (fatias B, C e D); `docs/prd/PRD-026-review-guide.md` (R23, R24).
- `<harness dir>/pdocs/brief-custo-coordenador-2026-12-14.md`, "Fatia D" e "Decisões em aberto (do dono)".

## Emenda (2026-12-26, 2.4.5)

A subida pelo diff no despacho do conferente saiu do mod; o `dh triagem depois` segue acusando a subida e o Coordenador a aplica por instrução. Onde este ADR diz que o mod trava ou pede os sinais, vale como histórico. Decisão do dono, exceção ao congelamento.
