# PRD-037 · Reduzir o custo da sessão principal do dh

| Campo | Valor |
|---|---|
| Status | entregue em 2026-12-14 |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-14 / 2026-12-14 |
| Tickets | a definir pelo planejador: uma tarefa por fatia (A, B, C, D); a trava de origem do mod entra na C (R28) |
| Origem | `<harness dir>/pdocs/brief-custo-coordenador-2026-12-14.md` e `<harness dir>/pdocs/relatorio-custo-dh-2026-12-14.html`; decisões do dono em 2026-12-14 (inclui a emenda do mesmo dia: `prova:`, ADR-022, tetos da eval e trava de origem) |
| Depende de | ADR-017 (contrato 1.0, experimental), ADR-020 (roteamento por nível), ADR-021 (conferência cega), PRD-032 (D3, retomar em sessão nova) |

## 1. Problema

O dono mediu o custo de três sessões do dh. A sessão principal (o Coordenador) respondeu por 53% a 70% do custo. O `qa-verifier` respondeu por 12,7% e o `builder` por 10,1%. Fonte: `<harness dir>/pdocs/relatorio-custo-dh-2026-12-14.html` (fato medido).

Fatos do relatório (citados, não remedidos aqui):

- O Coordenador relê de 137 a 204 mil tokens por volta e dá de 98 a 286 voltas por sessão.
- Cerca de 1 em 4 chamadas era a faixa de progresso de um mod do dono. O mod já está desligado, O dono manteve `autoCompactWindow` em 700000 (a redução para 200000, sugerida no relatório, foi recusada). Os dois pontos ficam fora do kit e fora deste PRD; o ganho da tarefa A vem só do convite à sessão nova e da retomada barata.
- O shell vinha um comando por volta. O caminho curto do nível simples gasta 4 voltas com 2 a 4 comandos cada.

Fatos do repositório (lidos em 2026-12-14):

- O kit não menciona `/clear` nem compactação. O PRD-032 D3 deixa "retomar em uma sessão nova" como escolha do dono (`docs/prd/PRD-032-lean-coordinator-context.md:192`).
- Nenhum subcomando do `dh` grava o `TRIAGE.md`. O Coordenador o grava por shell (`.skills/triage/SKILL.md:89-92`).
- O nível simples despacha sempre 1 `qa-verifier` cego (`AGENTS.md:22`, ADR-020, ADR-021 fase 1). Essa conferência custa 12,7% mesmo quando o critério é todo provável por comando.

Escopo autorizado: as frentes 1, 2, 4 e 5 do relatório. A frente 3 (conferir por feature), a 6 e a 7 ficam fora.

## 2. Solução

Quatro fatias, nesta ordem. A fatia D depende da B e da C.

- **A. Sessão nova convidada, retomada barata.** O relatório final de uma tarefa `verified` ou `blocked` convida a abrir sessão nova. O `/dh:resume` com `MEMORY.md` coerente lê o registro e a árvore sem despachar agente.
- **B. Aceite como lista fechada.** O critério de aceite do simples vira uma lista numerada "quando X, então Y". O `builder` e o `qa-verifier` leem a mesma lista. Problema fora da lista vira observação e não reprova.
- **C. Um subcomando do `dh` no lugar de várias voltas.** Três chamadas (antes do `builder`, depois do `builder`, fim) substituem os comandos de shell avulsos do caminho curto. O subcomando nasce experimental (ADR-017). A C leva também a correção da trava de origem do mod: mensagem de outra sessão não é pedido do dono (R28).
- **D. QA por comando no simples.** Quando todo item da lista é coberto por comando de gate e o diff não acusa veto, tamanho nem caminho crítico, o Coordenador não despacha `qa-verifier`. O selo é `provado`, prova por comando. O selo `verificado` continua sendo conferência por agente. O ADR-022 (`docs/adr/ADR-022-qa-por-comando-no-simples.md`, hoje `proposto`; passa a `aceito` no PR da tarefa D) registra a decisão e emenda o ADR-020 e o ADR-021. Cada item da lista traz `prova: <chave do project.yaml>`, congelada antes do `builder`. O estado do relatório continua `verified`, com `selo: provado`.

Termos deste PRD:

- **Coordenador**: a sessão principal que orquestra o dh.
- **lista de aceite**: a lista numerada de itens "quando X, então Y" que a sessão grava como critério do pacote cego.
- **gate**: os comandos de checagem listados no `project.yaml`.
- **`verificado`**: selo de conferência por agente (`qa-verifier`). **`provado`**: selo de prova por comando, sem agente. Os dois nunca se confundem.

### Aceite por tarefa (lista fechada)

**Tarefa A**

1. Quando uma tarefa ou fatia termina como `verified` ou `blocked`, então o relatório final traz uma linha que diz que o estado está em disco e que a próxima tarefa custa menos em sessão nova com `/dh:resume`. [requirement]
2. Quando `/dh:resume` roda e o `MEMORY.md` nomeia um próximo passo, então o Coordenador lê o `MEMORY.md`, roda checagens somente leitura e não despacha `repo-scout` nem `qa-verifier` para reconciliar. [requirement]
3. Quando o `MEMORY.md` e a árvore divergem, então a reconciliação por despacho continua valendo como hoje. [requirement]
4. Quando a tarefa termina, então o `/dh:auto` não para sozinho a cada fatia por causa do convite. [requirement]
5. Quando o texto da tarefa entra no kit, então `.agents/coordinator.md` continua com até 165 linhas. [requirement]

**Tarefa B**

1. Quando o Coordenador grava o critério, então ele é uma lista numerada de itens "quando X, então Y", cada um com `prova: <chave do project.yaml>` (ex.: `prova: test`), congelada antes do `builder`. [requirement]
2. Quando o `builder` é despachado no nível simples, então recebe a mesma lista que o conferente vai ler. [requirement]
3. Quando o `qa-verifier` encontra um problema fora da lista, então o relata como observação, e a observação não reprova. [requirement]
4. Quando um item da lista não tem observável, então o `qa-verifier` devolve o item como defeito do critério (regra atual, mantida). [requirement]
5. Quando o diff toca segurança, perda de dado ou caminho crítico, então reprova ou sobe de nível mesmo fora da lista. [requirement]

**Tarefa C**

1. Quando o Coordenador chama o subcomando antes do `builder`, então recebe numa só saída o harness dir, o campo `metrics`, o sha da base e o caminho do pacote; o subcomando já gravou a linha inicial do `TRIAGE.md`, guardou a lista de aceite e iniciou o pacote cego. [requirement]
2. Quando o Coordenador chama o subcomando depois do `builder`, então o pacote fecha e a saída traz arquivos e linhas do diff, os vetos lidos do diff e do caminho crítico, e o resultado de cada comando de gate. [requirement]
3. Quando o Coordenador chama o subcomando no fim, então ele grava a linha final do `TRIAGE.md` e limpa o pacote. [requirement]
4. Quando o runner de `evals/ab-impact` lê o `TRIAGE.md`, então o formato de 12 colunas é o de hoje. [requirement]
5. Quando um subagente tenta rodar o subcomando, então o mod nega. [requirement]
6. Quando `pacote-cego` e `harness-path` rodam como hoje, então continuam funcionando. [requirement]
7. Quando chega ao mod uma mensagem de outra sessão, com o valor de `origin.kind` provado no evento `prompt.submit` real (registrado no PR), então ela não reinicia o ciclo, não força nível e não é guardada como pedido do dono; só texto digitado pelo dono faz isso. [requirement]

**Tarefa D** (só depois de B e C)

1. Quando o pedido é simples e não forçado pelo dono, todo item da lista traz `prova:` com chave não nula do `project.yaml`, todos esses comandos saem com código 0 e a chamada pós-`builder` da tarefa C não acusa veto, tamanho nem caminho crítico, então o Coordenador não despacha `qa-verifier`. [requirement]
2. Quando qualquer uma dessas condições falha, então vale o fluxo atual (1 `qa-verifier` cego), sem mudança. [requirement]
3. Quando o caso é sem agente, então o relatório final traz o estado `verified` com `selo: provado`, nunca `verificado`; um "simples" forçado pelo dono nunca recebe `provado`. [requirement]
4. Quando o diff passa pela subida pós-diff e pela leitura do caminho crítico, então ambas rodam na camada portátil (`dh`), também sem o mod e sem despacho de `qa-verifier`; no caso `provado`, a conferência de caminho crítico antes do merge (item 9 do Coordenador) também é do `dh`. [requirement]
5. Quando o PR da tarefa D abre, então o ADR-022 existe e emenda o ADR-020 e o ADR-021, e `AGENTS.md:22,23,25,40` muda no mesmo PR. [requirement]

## 3. Regras

### Gerais

- R1 O PRD, o kit e os registros ficam em pt-BR (ADR-011); commits, código e comentários ficam em inglês.
- R2 O Coordenador não edita ativo do kit. Cada tarefa vai a um especialista (`AGENTS.md:40`).
- R3 O `dist/` só muda por `go run ./cmd/dh build`. Cada tarefa fecha com `go test ./...`, `go run ./cmd/dh validate .` e build sem diferença em `dist/`.
- R4 O PR que toca `hooks/` roda também `claude plugin test dist/claude-code/dev-harness`. O PR que toca `cmd/` ou `internal/` leva a prova de clone limpo.
- R5 A eval A/B paga roda só duas vezes, e só quando o dono mandar: depois da tarefa C (casos T1, T7 e T8, kit novo contra a 1.6.0, 3 rodadas, cerca de 18 execuções, teto de US$ 15) e depois da tarefa D (8 casos, 3 rodadas, cerca de 48 execuções, teto de US$ 40; T6 e T8 são guardas de qualidade, conforme o ADR-022 §3 e o aceite do dono de 2026-12-14). Rodada extra de caso em dúvida fica fora do teto e pede novo ok do dono. Se as pastas de resultado antigas existirem, a rodada deve usar `-reuse-from` para não pagar de novo o braço da 1.6.0. O teto vale para a eval inteira (as 3 rodadas somadas, não por rodada) e inclui o custo do juiz: US$ 15 depois da C e US$ 40 depois da D.
- R6 Cada tarefa remove os restos que torna obsoletos (premissa de limpeza) e leva as docs no mesmo PR, nunca em PR só de docs.

### Tarefa A

- R7 O convite é uma linha no relatório final de `verified` ou `blocked`. O kit não deve abrir sessão nova por conta própria, e o `/dh:auto` não deve parar a cada fatia (PRD-032 D3 se mantém).
- R8 O caminho barato do `/dh:resume` vale só quando o `MEMORY.md` nomeia um próximo passo e concorda com a árvore. Qualquer divergência volta ao caminho de reconciliação por despacho.
- R9 O texto novo do Coordenador deve caber nas 6 linhas de folga (`.agents/coordinator.md` tem 159 linhas; teto de 165). O texto que não couber vai para `.skills/context-handoff/SKILL.md`.
- R10 `docs/tutorial.html` deve descrever o convite e a retomada barata na seção "Sessão longa: handoff e resume".

### Tarefa B

- R11 A lista de aceite deve ter itens numerados, cada um no formato "quando X, então Y" com um observável e com `prova: <chave do project.yaml>` (decisão do dono, 2026-12-14). A marca aponta para um comando inteiro, não para um teste nomeado. O Coordenador a escreve antes do `builder`, o `ANTES.sha256` a congela e o `builder` não a altera.
- R12 O despacho do `builder` deve citar a lista de aceite, hoje ausente do `.agents/builder.md`. O ponteiro de 3 linhas do `qa-verifier` não aceita texto extra (`adapters/claude-code/plugin/hooks/lib/triage.ts:233`) e não deve mudar: a lista viaja no `criterio.md` do pacote.
- R13 Observação do `qa-verifier` fora da lista não deve reprovar. Segurança, perda de dado e caminho crítico tocado são a exceção e continuam reprovando ou subindo de nível.
- R14 O texto muda em `.skills/triage/SKILL.md`, `.agents/qa-verifier.md`, `.skills/regression-testing/SKILL.md`, `.agents/builder.md` e `.agents/coordinator.md`. As seções do brief cego (`TestBlindBriefSectionsAreSharedByTheSkillAndTheVerifier`) devem continuar nos dois primeiros.

### Tarefa C

- R15 O subcomando é novo no `dh`, com três ações (antes, depois, fim). O nome fica para o planejador.
- R16 O subcomando nasce experimental (ADR-017). Na mesma mudança, `docs/contrato.md`, o `usage()` em `cmd/dh/main.go` e `internal/kit/contrato_test.go` mudam, e o CHANGELOG diz que é experimental. A versão é menor.
- R17 O subcomando deve reusar o `pacote-cego` (`cmd/dh/pacote_cego.go`) e o `internal/harness/metrics.go`. Os comandos `pacote-cego` e `harness-path` não mudam de uso nem de saída.
- R18 O `TRIAGE.md` mantém as 12 colunas, na ordem de `.skills/triage/SKILL.md:94-102`. O runner lê as colunas 6 (forçado), 7 (subida) e 10 (hash do brief) em `evals/ab-impact/scripts/triage_log.go` e aceita `—`, vazio ou `nao` como "sem subida" (`evals/ab-impact/scripts/triage_log.go:25-29`); o subcomando grava sempre `—`.
- R19 O mod deve negar o subcomando a subagente. O guard atual só protege `Write` e `Edit` de `TRIAGE.md` (`adapters/claude-code/plugin/hooks/runtime-guard.ts:6,94-116`) e não cobre comando de shell; a regra nova segue o modelo de `gh-guard.ts`. O subagente `qa-verifier` deve continuar podendo rodar `dh pacote-cego conferir`.
- R20 O texto "Caminho curto do simples" (`.skills/triage/SKILL.md:85-111`) deve passar de 4 voltas para 3 chamadas do subcomando. O texto deve manter `git rev-parse --short HEAD`, `<base>`, `dh pacote-cego fechar <dir>` e `git diff --numstat <base>` enquanto `TestSimpleShortPathAndFinalReportLineStayInTheProse` os exigir; o teste muda junto, se o texto mudar.
- R21 Os rótulos `Triagem:`, `Subi de` e `verificado` não mudam: o `evals/ab-impact/scripts/trace.go` os lê (`trace.go:34-35,181-187`) e o `rotulos_test.go` os prende.

### Tarefa D

- R22 A dispensa do `qa-verifier` exige as quatro condições do ADR-022 §3, todas lidas pelo `dh` na chamada pós-`builder`: (1) linha de triagem `SIMPLES` e não forçada pelo dono; (2) todo item com `prova:` de chave não nula do `project.yaml` (item sem marca, com chave desconhecida ou nula não é coberto); (3) todos os comandos citados saem com código 0; (4) o diff não acusa tamanho (até 3 arquivos e 40 linhas de produção, ou 2 e 40 só de texto), nem toca `project.yaml` ou `review_guide`, e o `dh` procura nele só os vetos de caminho ou de palavra (V1, V2, V3, V4, V8) e o caminho crítico (V5); V6, V7 e V9 são vetos do pedido, julgados na triagem e cobertos pela condição (1), linha `SIMPLES` não forçada. Falhou uma, inclusive gate vermelho, vale o fluxo atual (1 `qa-verifier` cego). O `dh` confere só a forma da marca, não se o comando prova o item. Ficam fora do caminho novo o texto trivial (ADR-018), `triage: off` e o modo `none`.
- R23 O selo `provado` deve aparecer em `.skills/triage/SKILL.md` (seção "Selo e relatório"), em `.agents/coordinator.md` e em `docs/glossario.md` §7. O estado do relatório continua `verified` (a lista de estados é contrato da 1.0), com `nível: simples` e `selo: provado`; a coluna "resultado do verificador" do `TRIAGE.md` ganha o valor `provado`, gravado pela chamada de fim a partir do veredito que o `dh` deixou no pacote. Nenhum relatório deve escrever `provado` e `verificado` para o mesmo pedido.
- R24 A subida pós-diff (`lockFromDiff` e `rises`, `adapters/claude-code/plugin/hooks/lib/triage-wire.ts:89,116-138`, hoje só no `agent.spawn`) e a leitura do `review_guide` e dos globs de "Caminhos críticos" (V5, hoje só do `qa-verifier`, `.agents/qa-verifier.md:63`) passam a rodar no `dh`, que lê o guia da revisão base (`git show <base>:<caminho>`), nunca da árvore, e devolve só `caminho crítico tocado: sim (<glob>)` ou `não`. A cópia TS das travas (`lockFromDiff`, `PATH_VETOES`, `WORD_VETOES`, `diffSignals`) sai do mod no mesmo PR, e o mod passa a pedir os sinais ao `dh` em modo somente leitura; ele continua trava por cima, no despacho do conferente (decisão do dono de 2026-12-13 e de 2026-12-14). O item 9 do Coordenador, no caso `provado`, usa o mesmo leitor sobre os arquivos do PR; nos outros níveis não muda.
- R25 O ADR-022 emenda o ADR-020 §3 e o ADR-021 fase 1. Mudam no mesmo PR: `AGENTS.md:22,23,25,40` (conferência cega é o `:23`, não o `:40`); `.agents/coordinator.md:48,73,76,80,116,158` (o `:49`, escrita trivial do ADR-018, não muda); `.commands/build.md:15` (simples: 1 `qa-verifier` cego, ou `provado` nas quatro condições); `.skills/triage/SKILL.md:20,27,48,66,142-146` e "Subida pós-diff" (`:158-162`, hoje "o mod confere"); `evals/ab-impact/scripts/route.go:54-66`. As linhas vêm do ADR-022 §4 e valem na base de 2026-12-14.
- R26 O runner de `evals/ab-impact/scripts` deve ler o caso sem agente. Hoje um simples sem `qa-verifier` aparece como vazamento (`triage_log.go:80-81`) e como divergência de rota (`route.go:60-70`). A leitura do selo deve casar `provado` como palavra inteira: `aprovado` contém `provado`.
- R27 O ADR-022 não faz parte deste PRD; o PRD só referencia o caminho. O PRD não o edita.

### Trava de origem do mod (tarefa C)

- R28 Só texto digitado pelo dono abre ciclo, força nível e é guardado como pedido. Em `adapters/claude-code/plugin/hooks/panel.ts:406-407`, `triageSubmit` e `triageSave` recebem `e.origin?.kind`, e `hooks/lib/triage-wire.ts:31,45` só ignora `task-notification`. Uma mensagem de outra sessão (`<cross-session-message>`) cai como pedido e `parseForce` (`hooks/lib/triage.ts:20`) leu "casos T1, T7 e T8 (os simples)" como "simples" forçado, o que fez o mod negar o `qa-verifier` de uma tarefa `completo` mesmo com a linha `completo` no `TRIAGE.md` (falso positivo observado em 2026-12-14). A correção ignora também a mensagem de outra sessão, nos dois pontos, pelo valor de `origin.kind` provado no evento real (`peer` é a hipótese a provar), e leva teste em `triage.engine.test.ts` ou `blindpack.engine.test.ts` com o valor provado de `kind`. Quem escolhe entre lista de exclusão (`task-notification`, `peer`) e lista de inclusão (só `composer`) é o planejador, com a prova do valor que o evento do mod realmente entrega. `hooks/**` é caminho crítico (`REVIEW.md`): o PR da C pede o ok do dono no merge.

## 4. Docs

- `.agents/coordinator.md`, `.agents/builder.md`, `.agents/qa-verifier.md`: convite, lista de aceite, dispensa e selo (R7, R9, R12 a R14, R22, R23, R25).
- `.skills/triage/SKILL.md`, `.skills/regression-testing/SKILL.md`, `.skills/context-handoff/SKILL.md`: caminho curto, lista de aceite, retomada barata e selo (R8, R11, R14, R20, R23).
- `README.md:110` (lista de subcomandos do `dh` por classe): acrescentar o subcomando novo como experimental (R16) e o selo novo, se o README o mencionar.
- `.commands/resume.md`, `.commands/auto.md`: retomada barata e `/dh:auto` sem parada extra (R7, R8).
- `docs/tutorial.html`: sessão longa e caminho curto (R10).
- `cmd/dh/main.go`, `cmd/dh/pacote_cego.go`, `internal/harness/metrics.go`, `adapters/claude-code/plugin/hooks/runtime-guard.ts`, `adapters/claude-code/plugin/hooks/panel.ts`, `adapters/claude-code/plugin/hooks/lib/triage.ts`, `adapters/claude-code/plugin/hooks/lib/triage-wire.ts` e os testes `*.engine.test.ts` do mod: subcomando, trava, trava de origem e subida pós-diff (R15 a R19, R24, R28).
- `docs/contrato.md`, `internal/kit/contrato_test.go`, `internal/kit/triage_levels_test.go`, `internal/kit/rotulos_test.go`, `docs/glossario.md`: contrato, testes de prosa e rótulos (R16, R20, R21, R23).
- `evals/ab-impact/scripts/trace.go`, `route.go`, `triage_log.go`: leitura do caso `provado` (R18, R26).
- `AGENTS.md` (`:22,23,25,40`), `CHANGELOG.md`, `docs/adr/ADR-020-roteamento-por-nivel.md`, `docs/adr/ADR-021-conferencia-cega.md`, `docs/adr/ADR-022-qa-por-comando-no-simples.md`: regras, emendas e versões (R16, R25).

## Apêndice

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Forçar sessão nova a cada fatia (`/clear` automático) | Contradiz o PRD-032 D3 e a decisão do dono: o kit convida, não força. |
| Um PRD por fatia | O dono pediu um PRD só, com uma tarefa por fatia e um ADR para a D. |
| Reusar o selo `verificado` para a prova por comando | O dono separou os selos: `verificado` é agente, `provado` é comando. |
| Subcomando público já na tarefa C | O dono quer experimental até a D provar o desenho. |
| Reavaliar todos os evals do projeto | Pauta futura do dono; fora de escopo. |

### Divergências do brief achadas pelo ADR-022

- A conferência cega está em `AGENTS.md:23`, não em `:40`; `:40` (checagem do Coordenador) e `:25` (selo da conferência) também mudam.
- `.agents/coordinator.md:73` e `:116` também mudam, além de `:48,76,80,158` (o `:49` não muda).
- `.skills/triage/SKILL.md` muda em `:27`, `:48`, `:66` e `:158-162`, além de `:20` e `:142`.
- `evals/ab-impact/scripts/route.go:54-66` (`routeByDelegation`) também muda: sem `qa-verifier`, devolve vazio e marcaria divergência.

### Riscos e decisões pendentes

- Risco: o teste `contrato_test.go` aceita só `público` e `interno` nas linhas de `dh ...` e só 3 comandos `/dh:` experimentais (`contrato_test.go:19,147-157`); o ADR-017 permite "experimental ou interno". · mitigação: o planejador escolhe entre estender a marca `experimental` aos subcomandos e listar o novo subcomando depois de `internos:`; a decisão do dono (nasce experimental) não muda.
- Risco: `aprovado` contém `provado`; uma busca por substring confunde os dois selos. · mitigação: R26.
- Risco: o nível simples sem `qa-verifier` perde a conferência independente quando o critério é fraco. · mitigação: R22 exige cobertura por comando de todo item e volta ao fluxo atual na falha.
- Risco: a `coordinator.md` tem 6 linhas de folga até o teto de 165. · mitigação: R9.
- Decisão fechada (2026-12-14): os tetos de R5 (US$ 15 depois da C, US$ 40 depois da D) foram confirmados pelo dono diretamente. Não há mais "a confirmar". A rodada ainda só roda quando o dono mandar.
- Decisão 1, fechada (2026-12-14): como um item declara o comando que o cobre. Resposta do dono: cada item traz `prova: <chave do project.yaml>` (ex.: `prova: test`), congelado antes do `builder` (R11, R22). Dívida aceita: a chave aponta para o comando inteiro, não para um teste nomeado.
- Decisão pendente 2: o valor real de `origin.kind` que o evento `prompt.submit` do mod entrega para mensagem de outra sessão. Fato lido: nos transcritos de sessão, a mensagem cross-session aparece com `"origin":{"kind":"peer"}` (2 ocorrências neste projeto; as outras são `human` e `task-notification`). Não verificado: o evento do mod usar o mesmo valor (os testes só usam `composer` e `task-notification`, e o transcrito grava `human` onde o teste grava `composer`). Hipótese: o evento entrega `peer`. Como estaria errada: o evento entrega outro rótulo ou nenhum. · bloqueia: a escolha de R28, não a tarefa.
- Nota de verificação: `go test ./...` não foi rodado na escrita deste PRD. O estado dele hoje, o conteúdo exato dos testes de prosa que as tarefas vão mudar e o texto das linhas do `dh doctor` sobre o tamanho do `MEMORY.md` (`internal/doctor/harness.go:123-136`, orçamento de 40000 bytes, sem teto em linhas) são não verificados.

## 5. Resumo executado

Escrito em 2026-12-14 pelo `docs-guide`, a partir do histórico git (`8e5f1f4..5e0c63a`), do CHANGELOG, dos testes na árvore e dos `TASK.md`. Os corpos dos PRs vêm de `tasks/PRD-037/reports/pr-bodies.md` (seção Evidence de cada PR, salva pelo Coordenador). O QA de B, C e D foi respondido no texto do agente, e o corpo do PR é o registro dele. As revisões rodaram em modelos Claude, porque as CLIs externas estavam indisponíveis em 2026-12-14 (decisão do dono).

- **Entregue:** as quatro fatias da Solução foram mescladas na `main` (A, 1.7.0, #120; B, 1.8.0, #121; C, 1.9.0, #122; D, 1.10.0, #123): convite à sessão nova e retomada barata, lista de aceite fechada com `prova:`, `dh triagem antes|depois|fim` (experimental) com a trava de origem do mod, e a dispensa do `qa-verifier` com o selo `provado` (ADR-022 `aceito`).
- **Regras** (teste = função em `internal/kit`, `cmd/dh`, `evals/ab-impact/scripts` ou `*.engine.test.ts`):
  - R1, R2, R6: Honradas. Commits em inglês; as tarefas foram a especialistas; docs no mesmo PR (CHANGELOG, tutorial, glossário, contrato).
  - R3: Honrada. Corpos dos PRs #120 a #123 (`tasks/PRD-037/reports/pr-bodies.md`, seção Evidence): `go test ./...`, `dh validate` com 0 erros e `dh build` sem diferença em `dist/` em cada um.
  - R4: Honrada. Clone limpo com binários idênticos em A, B, C e D; `claude plugin test` 379/0 na C (#122) e 376/0 na D (#123), as duas que tocam `hooks/` (`pr-bodies.md`).
  - R5: Honrada como restrição. Nenhuma eval paga rodou no lote; a de depois da D só roda com ordem do dono (decisão c).
  - R7: Honrada. `TestSessionInvitationIsAFinalReportLine`, `TestAutoDoesNotStopForTheInvitation`.
  - R8: Honrada. `TestCheapResumeIsConditionalAndFallsBackToReconciliation`.
  - R9: Honrada. `.agents/coordinator.md` tem 160 linhas; `TestCoordinatorStaysWithinItsLineCeiling`.
  - R10: Honrada. `TestTutorialLongSessionSectionDescribesInviteAndCheapResume`.
  - R11, R13, R14: Honradas na prosa (`.skills/triage/SKILL.md`, `.agents/qa-verifier.md`, `.skills/regression-testing/SKILL.md`, `.agents/builder.md`, `.agents/coordinator.md` no diff da #121); `TestBlindBriefSectionsAreSharedByTheSkillAndTheVerifier` segue no código. Teste dedicado da TB por nome: não achado; a evidência é o diff.
  - R12: Honrada. `.agents/builder.md:99` cita a lista; o ponteiro de 3 linhas segue em `.skills/triage/SKILL.md` e `hooks/lib/triage.ts`, e o diff `8e5f1f4..5e0c63a` desse arquivo não toca nenhuma linha do ponteiro (conferido por grep no diff).
  - R15, R16: Honradas. `cmd/dh/triagem*.go`, `TestTriagemThreeCalls`; `docs/contrato.md` e `contrato_test.go` (`dh triagem` experimental); CHANGELOG 1.9.0.
  - R17: Honrada. `cmd/dh/triagem.go` importa `internal/blindpack` e chama `metricsFor`; `TestTriagemLeavesOldCommands` prova que `pacote-cego` e `harness-path` seguem.
  - R18, R21: Honradas. `TestRunnerReadsRowsWrittenByDhTriagem`, `TestRiseColumnReadsNoRiseSpellings`, `rotulos_test.go`.
  - R19: Honrada. `hooks/lib/triagem-guard.ts` nega `dh triagem` a subagente e não casa `dh pacote-cego conferir`.
  - R20: Honrada. `TestSimpleShortPathAndFinalReportLineStayInTheProse`, ajustado junto com o texto.
  - R22: Honrada. `TestProvadoHappyPath`, `TestProvadoFailuresKeepTheCurrentFlow`, `TestProvaMarkReadsTheWholeKey`, `TestSizeAndVetoParityWithTheOldModTable`.
  - R23: Honrada. `docs/glossario.md` (+3 linhas), `.skills/triage/SKILL.md`, `.agents/coordinator.md`; `TestProvadoSecondPassClearsTheVerdict`.
  - R24: Honrada. O CHANGELOG 1.10.0 diz que `lockFromDiff`, `PATH_VETOES`, `WORD_VETOES` e `diffSignals` saíram do mod e que ele pede os sinais a `dh triagem depois --sinais`; `TestSinaisLinesTheModReads`, `TestTriagemReadOnlyModes`.
  - R25: Honrada. No diff da #123: `AGENTS.md`, `.agents/coordinator.md`, `.commands/build.md`, `.skills/triage/SKILL.md`, `evals/ab-impact/scripts/route.go`, ADR-020, ADR-021 e ADR-022 (`aceito`); QA da #123 aprovou os 7 critérios. Linha a linha: não conferida aqui.
  - R26: Honrada. `TestSealProvadoIsAWholeWord`, `TestProvadoRunIsSimpleWithoutLeakOrDivergence`.
  - R27: Honrada. Este PRD só referencia o ADR-022.
  - R28: Honrada com risco aceito. A trava ignora `task-notification`, `peer` e o prefixo `<cross-session-message` (`hooks/lib/triage-wire.ts:45`; `triage.engine.test.ts`). O valor `peer` foi inferido da transcrição e não provado no evento `prompt.submit` do mod. O dono aceitou o merge com esse risco (decisão b); a Decisão pendente 2 segue aberta como medição.
- **Decisões do dono no lote:** (a) `autoCompactWindow` fica em 700000; o ganho da A vem só do convite e da retomada barata. (b) o risco da R28 acima. (c) a eval paga roda só depois da D, não depois da C. (d) CLIs externas indisponíveis; revisões em modelos Claude.
- **Tickets:**

| Id | Lane | Veredito e evidência |
|---|---|---|
| PRD-037-A | backend | Mesclada #120 (1.7.0); QA aprovado 8/8; `passou` (`tasks/PRD-037-A/reports/qa-1.md`); revisão em `codex-code-1.out.md` |
| PRD-037-B | backend | Mesclada #121 (1.8.0); QA aprovado 6/6; revisão sem achado bloqueante (`pr-bodies.md`) |
| PRD-037-C | backend | Mesclada #122 (1.9.0), com o ok do dono por `hooks/**`; QA aprovado 8/8, `claude plugin test` 379/0 (`pr-bodies.md`) |
| PRD-037-D | backend | Mesclada #123 (1.10.0), com o ok do dono por `hooks/**`; QA aprovado nos 7 critérios, `claude plugin test` 376/0 (`pr-bodies.md`) |
| PRD-037-TA a TD | teste | Testes na árvore (lista nas Regras); `TASK.md` "concluída"; evidência nos corpos dos PRs |

- **Docs:** `.agents/coordinator.md`, `builder.md`, `qa-verifier.md`; `.skills/triage`, `regression-testing`, `context-handoff`; `.commands/auto.md`, `build.md`, `resume.md`; `docs/tutorial.html`, `docs/contrato.md`, `docs/glossario.md`; `AGENTS.md`; ADR-020, ADR-021, ADR-022; CHANGELOG 1.7.0 a 1.10.0.
- **Fora de escopo:** a eval A/B paga depois da D (sem ordem do dono); as frentes 3, 6 e 7 do relatório; `autoCompactWindow` e o mod de faixa de progresso (fora do kit); a prova de que `origin.kind` do evento do mod vale `peer`; reavaliar todos os evals.

## Emenda (2026-12-26, 2.4.5)

A negação de `dh triagem` em subagente (R19) e a trava pós-diff do mod saíram; valem como instrução em texto. Decisão do dono, exceção ao congelamento.
