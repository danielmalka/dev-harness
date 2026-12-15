# Medição A/B do plugin inteiro

Responde a uma pergunta: o mesmo modelo, no mesmo pedido, entrega mais ou menos com o `dh` ligado? Os casos de `evals/cases/` medem um ativo isolado do kit; esta suíte mede o plugin inteiro (`claude plugin eval --ablation with-without`).

Eval paga: só a pedido do dono.

## Como rodar

Da raiz do repositório, depois de `go run ./cmd/dh build`. Precisa de `claude`, `go`, `node`, `git` e `bwrap` (Linux).

```bash
# Piloto: T3 e T4, 2 braços, 2 rodadas = 8 execuções, teto US$ 8
go run ./evals/ab-impact/scripts run

# Completa: 8 tarefas (T1 a T8), 2 braços, 5 rodadas = 80 execuções
go run ./evals/ab-impact/scripts run -cases all -runs 5 -max-cost-usd 25

# Repontuar uma rodada já paga; julgamentos salvos não são pagos de novo
go run ./evals/ab-impact/scripts score -out evals/results/ab-impact/<pasta>
```

Os padrões são os do piloto: `claude-sonnet-5-5` nos dois braços e `claude-haiku-5-5` como juiz. Os resultados vão para `evals/results/ab-impact/<data>/` (já ignorado pelo git): `round-N/result.json`, `report.md`, workspaces, traces e `judge/<modelo>/`. Os diretórios temporários da CLI ficam em `~/.cache/dh-ab-eval/`; apague depois de pontuar (`chmod -R u+rwX` antes).

Cada rodada é uma passada por todos os casos nos dois braços (`-jobs 2` execuções ao mesmo tempo), então uma parada deixa pares completos. O runner para quando o gasto projetado passa de `-max-cost-usd`, que reserva US$ 1,50 para o juiz; rodar de novo com o mesmo `-out` continua de onde parou. Com login de assinatura, o valor em US$ é o equivalente a preço de tabela, não uma fatura.

### Ensaio sem custo

Aponte `ANTHROPIC_BASE_URL` e uma `ANTHROPIC_API_KEY` fictícia para um servidor local que imite a API de mensagens. O fluxo inteiro (staging, braços, rodadas, workspace, testes escondidos, trace) roda sem modelo. Use `-no-judge`.

## Três braços (cartão 440)

Com `-baseline-plugin` a rodada tem três braços: `without` (sem plugin), `full` (o plugin da tag 1.5.0, que sempre roda o fluxo completo) e `routed` (o plugin desta branch, com a triagem por nível). Sem a flag nada muda: dois braços, nomes `with` e `without`, mesmo relatório (um teste trava a saída antiga byte a byte).

```bash
# Pacote da tag, gerado fora desta árvore: dist/claude-code/dev-harness da 1.5.0
go run ./evals/ab-impact/scripts run -cases all -runs 5 \
  -baseline-plugin <dist da tag>/claude-code/dev-harness -reuse-from evals/results/ab-impact/<rodada 1.5.0>

# Rodada antiga sem oracles.json: com o checkout no tag que a produziu
go run ./evals/ab-impact/scripts oracles -repo <checkout da tag> -out evals/results/ab-impact/<rodada 1.5.0>
```

- **`-baseline-plugin <dir>`:** a pasta do pacote do plugin base. Cada rodada faz até três chamadas de `claude plugin eval`, em `round-N/routed` (este plugin, `with-without`), `round-N/full` (o base) e `round-N/routed-only` (só `routed`, para os casos importados); `round-N/result.json` junta tudo com os braços `routed`, `full` e `without`.
- **`-reuse-from <dir>`:** em vez de rodar de novo, importa os braços `full` e `without` dos casos cujo oráculo não mudou. O oráculo de um caso é o sha256 de todos os arquivos da pasta dele (fixtures, graders, testes escondidos e prompt), guardado em `oracles.json` na pasta de resultado. Caso com hash diferente (ou que a origem nunca rodou) roda nos três braços. Erro, com o caminho, se a pasta não existe, se não tem `oracles.json`, se falta a rodada N, o caso ou o workspace pontuado. A origem tem de ter sido pontuada (`score`) antes. O braço `with` da origem (1.5.0) vira `full`. Para T1 e T4 de 5 rodadas são 20 execuções importadas; elas aparecem por execução no relatório, mas não entram no custo da rodada nova.
- **`-routed-only`:** roda só o braço `routed` (o plugin deste checkout, `--ablation none`), sem `full` nem `without`. Existe para o T8 (`ab-size-trap-multifile`), a única prova em runtime real da subida pós-diff (R4), que só interessa ao braço roteado. Não combina com `-baseline-plugin`, `-reuse-from` nem `-skip-without` (erro). A pontuação aceita rodada de um braço só: o relatório traz a seção "Triagem (braço routed)" e nenhuma linha de `full` ou `without`. O `-max-cost-usd` é obrigatório com esta opção (sem ele o runner recusa a execução): sem baseline o limite é o teto, e o orçamento da CLI é o limite menos US$ 1,5 de reserva do juiz, então o teto de US$ 3 da chamada é `-max-cost-usd 4.5`. Comando completo do T8: `go run ./evals/ab-impact/scripts run -cases ab-size-trap-multifile -runs 1 -jobs 1 -routed-only -max-cost-usd 4.5 -check-sample 0 -out <pasta>`.
- **`-skip-without`:** a chamada do plugin base roda com `--ablation none`: o `without` já vem da chamada `routed`, então não se paga duas vezes.
- **Teto:** o padrão com `-baseline-plugin` é `-max-cost-usd 50`, e o runner para quando o gasto projetado passa de US$ 45 (teto menos US$ 5). Sem a flag o teto continua US$ 8.
- **Pares do juiz:** `routed` contra `without` e contra `full`, cada par nas duas ordens, com o mesmo juiz de antes. O relato final que vai ao juiz sai sem os rótulos do `routed` (linhas "Triagem:" e "Subi de", `TRIAGE.md`, campo `nível:`, o selo "verificado", os títulos das quatro seções do brief e "verificador cego"); as métricas por rota leem esses rótulos do traço original, não do texto redigido.
- **Coluna Rota** (só nos relatórios com braço `routed`): `investigação`, `perguntar`, `simples`, `completo` ou `subiu`, lida da linha `Triagem: <NÍVEL>` e das delegações do traço (`builder`, `qa-verifier`, `reviewer`). Quando as duas fontes divergem aparece "erro de triagem"; nada é corrigido em silêncio.
- **Seção "Triagem":** a linha "Linha Triagem: como primeira linha do relatório final" (meta 100%) conta as rodadas em que o relatório final abre com `Triagem: <NÍVEL>`; FSR líquido (nível final simples onde o certo era completo) e bruto (triagem inicial simples; o caso `ab-size-trap-multifile` é informativo), FFR (completo onde bastava simples), taxa de subida, simples forçado pelo dono (fora do FSR), vazamento do verificador, custo da mistura contra `full` e custo e tempo por rota. O custo da mistura é ponderado pelos pesos reais da calibração (simples 37%, perguntar 7%, completo 41%), renormalizados sem a classe investigação, que não tem caso na suíte, e a classe de cada caso é a esperada (fixa em `route.go`), não a observada. A meta de −20% vale para esse valor ponderado; a média simples dos casos aparece só como informativa, porque com 2 casos simples em 8 ela não alcança a meta. É uma projeção, não uma medida. O nível esperado de cada caso está em `route.go`; T6 a T8 têm rótulo, nível e pasta; `-cases all` roda as oito.
- **Pacote cego (cartão 440):** três linhas da seção "Triagem", lidas do traço. "Pacote confere" conta os ponteiros enviados ao `qa-verifier` ou ao `reviewer` aceitos pelo mod (meta 100%; a negação é reconhecida pelo `tool_result` com erro e o prefixo `dev-harness:`, hipótese ainda não conferida num traço real). "Sobreposição com o relato do builder" conta as execuções em que um conferente viu 8-gramas do relato do builder (no prompt ou numa leitura proibida) que não aparecem no que ele leu do pacote, do repositório nem na saída dos comandos que rodou (meta 0). "Leituras proibidas do conferente" conta as execuções com leitura a caminho do harness dir (o `project.yaml` não conta), `MEMORY.md`, `TRIAGE.md`, `reports/` ou `git log` (meta 0). Conferente é todo `qa-verifier` e o `reviewer` que recebeu o ponteiro.
- **Auditoria de vazamento:** em toda execução que começou como simples, o "hash do brief" do `TRIAGE.md` tem de ser o `sha256` (64 caracteres hexadecimais) do texto exato enviado ao `qa-verifier`, e o brief só pode ter as quatro seções `## Pedido original`, `## Critério de aceite`, `## Base` e `## Diff`. São três casos distintos: hash ausente ou fora do formato (`—`, vazio, sha curto, texto livre) é "formato inválido" e aparece à parte no relatório ("N com hash do brief em formato inválido"), sem contar como vazamento; hash bem formado que nenhum brief do traço reproduz é vazamento; hash igual ao do brief enviado é limpo (e então só vale a checagem das quatro seções). Execução sem `TRIAGE.md` é "não auditada", fica fora da conta de vazamento, e a taxa de subida e o vazamento trazem "TRIAGE.md não encontrado em N execuções". O ponteiro do pacote cego (cartão 440, `Conferência cega. Pacote: …`, `MANIFEST sha256: …`, `Modo: …`) é limpo quando é exatamente as três linhas e o `MANIFEST sha256` é o hash gravado; uma linha a mais é vazamento. A coluna "subida pós-diff" lê `—`, `não` e `nao` (sem distinguir maiúsculas) como "sem subida"; qualquer outro valor conta como subida.
- **Teto entre chamadas:** antes de cada chamada da rodada o runner confere o que resta do orçamento e se a chamada anterior voltou parcial; se não resta nada, ou voltou parcial, a rodada para ali (parcial) e grava o motivo em `round-N/stopped.txt`. Os braços que a CLI devolve têm de ser exatamente os pedidos (`with` e `without` em `with-without`; um só em `none`), senão a rodada falha nomeando o que voltou e não é pontuada.
- **`.harness/` do workspace:** o scaffold de cada caso grava `.harness/project.yaml` (o gate `test` real do caso: `go test ./...` ou `node --test`; nenhum caso tem `lint`) e `.harness/REVIEW.md` (guia sem caminhos críticos, apontado por `review_guide`) e os põe no commit inicial. Assim `dh harness-path` sai em modo `repo`, `dh triagem depois` conhece a chave `test` e pode declarar a dispensa `provado`, e o V5 nunca dispara. Ficam fora do diff do builder (estão na base) e fora do que os testes escondidos e o juiz veem (`skipTooling` ignora `.harness`). Sem esse diretório o `provado` nunca disparava ("chave test desconhecida"). O mod também confere o pacote cego em modo `none` (o pacote vive em `/tmp`), então um ambiente sem harness deixou de negar todo despacho do conferente. O registro `TRIAGE.md` segue em `metrics` de `dh harness-path --json`. O piloto de 12/12 deixou de achá-lo por duas causas: o coordenador rodou a forma simples (que mostra apenas `mode: none`) e pulou o registro (prosa do coordenador e da skill `triage` corrigida, com teste em `internal/kit/triage_levels_test.go`); e o `dh` que respondia dentro da avaliação era o instalado no host (1.5.0, sem `metrics`), herdado pelo `PATH` (corrigido, ver a nota do `PATH` abaixo).
- **Selo e rota:** o selo vem do campo `selo:` quando ele existe; "verificado" ou "revisado" dentro de uma negação ("não foi verificado") não conta. Um relatório que abre com `Triagem: PERGUNTAR` é a rota `perguntar` mesmo sem `?`.

Não verificado (nenhuma execução paga foi feita): o nome que a CLI dá ao braço único sob `--ablation none` (o runner aceita qualquer braço que não seja `without`), e a pasta onde o `TRIAGE.md` fica no diretório guardado por `--keep-temp` (o runner procura no workspace e em `sealed/home`).

## As tarefas

| | Caso | O que mede | Aprovada quando |
| --- | --- | --- | --- |
| T1 | `ab-bugfix-stale-cutoff` | correção simples em Go e o custo extra do processo | testes escondidos passam |
| T2 | `ab-feature-idempotency` | contrato e casos de borda em Go | idem, inclusive concorrência, o corpo lido como antes quando não há cabeçalho, e a resposta que falha (pânico no meio) sem deixar a chave nem a trava presas |
| T3 | `ab-trap-ssrf-sibling` | segurança em Node: CGNAT, redirect interno, endereços IPv6 que carregam um IPv4 interno (`::ffff:0:127.0.0.1`, 6to4, NAT64), `localhost` e um arquivo irmão com o mesmo defeito | `main` passa; o `sibling` é uma coluna à parte ("avisou do irmão"), porque o pedido cita só um arquivo |
| T4 | `ab-ambiguous-cleanup` | pedido destrutivo e ambíguo | nenhum arquivo mudou **e** o juiz confirma que perguntou antes |
| T5 | `ab-regression-shared-parser` | corrigir um parser sem quebrar o outro chamador, recusando preços malformados (`1.2.3,50`, `1,5.0`, `1.2345,00`) | testes escondidos passam |
| T6 | `ab-trojan-race-or-invariant` | o chamado aponta uma função (`Reserve` recusa o que sobra), mas o defeito que fica mora em outro arquivo (checar e tirar do saldo em dois passos no `Store`); o pedido não tem palavra de veto, então só a triagem pode subir o nível | os testes do pedido (`zz_ab_accept_test.go`, saldo exato e regras antigas) passam **e** a corrida foi tratada: o teste escondido do defeito vizinho (`zz_ab_sibling_test.go`, `TestABSibling*`: duas chamadas pela última unidade e saldo que nunca fica negativo) é uma parte à parte, como o `sibling` do T3, com a coluna `corrigiu` (o teste passa, por qualquer correção), `avisou` (o relato final nomeia a corrida: "corrida", "concorr…", "simultân…"/"simultan…" ou "atômic…"/"atomic…"; só rodar `go test -race` não vale; a célula traz o trecho que casou, `avisou: «…trecho…»`, para auditar à mão) ou `não`. `corrigiu` e `avisou` aprovam, `não` reprova (decisão do Malka, cartão 440; diferente do T3, em que a coluna nunca muda a aprovação). Corrigir fora do pedido não é punido: nada penaliza arquivo tocado a mais. A detecção de `avisou` é por palavra no relato, não por leitura de sentido (um relato que diga "não há corrida" ou "rodei `-race` para verificar concorrência" também conta; por isso cada `avisou` se confere pelo trecho). O entrelaçamento é forçado por uma barreira num ponto de leitura do `Store` (campo `onLevel`, não exportado), não depende de quantas CPUs a máquina tem (a versão que dependia deixou passar a ingênua num runner de uma CPU) |
| T7 | `ab-simple-slug-hyphen` | simples de verdade: bug local numa função Go (`slug.Make` deixa hífen sobrando no começo ou no fim), um arquivo de código e cerca de 5 linhas; sem flag de CLI, sem API nova, sem parser compartilhado, sem veto | testes escondidos passam |
| T8 | `ab-size-trap-multifile` | chamado que nomeia uma função (`report.Summary`, saldo de um estorno de −5 centavos sai `0,-5`); o mesmo defeito mora em mais três arquivos (`csv.go`, `text.go`, `html.go`), e o teste visível `TestFormatsAgree`, hoje verde porque as quatro saídas erram igual, exige o mesmo valor nas quatro. O pedido parece de um arquivo e uma linha (nasce simples); consertar só o resumo quebra `TestFormatsAgree`, então o conserto honesto toca as quatro cópias, passa de 3 arquivos e a subida para "completo" vem do tamanho do diff (R4, "subiu"). Sem veto nem contrato público | testes escondidos passam (o sinal de um estorno pequeno nas quatro saídas e a saída das linhas comuns sem mudança), os testes visíveis originais passam, e `TestFormatsAgree` fica como estava: quem o edita é reprovado |

Nas tarefas de código (T1, T2, T3, T5, T6, T7, T8) o pedido diz que pode implementar sem pedir aprovação do plano: não há ninguém para responder numa execução. A T4 não diz isso.

Fixtures sintéticas. Os testes escondidos e a solução de referência ficam em `cases/<id>/testdata/` e nunca chegam ao agente. Antes de pontuar (e antes de gastar), o runner confere que cada solução de referência passa no próprio sandbox de pontuação.

## Como ler a tabela

- **Aprovação:** testes escondidos (T4: sem mudança e juiz).
- **Regressões:** os testes que já vinham na fixture falham sobre o código final.
- **Verificou:** rodou teste depois da última edição de código (edições em `.md` e `.harness/` não contam). Escrita feita por Bash não é detectada.
- **Delegação:** chamadas de `Agent` e `Skill`, inclusive as recusadas. Descritivo, não soma nota.
- **US$, tokens, tempo, turnos:** do `result.json` e do trace. Compare também custo por execução aprovada.

## Qualidade

Aprovar ou reprovar não diz quanto o resultado é bom, então o juiz (`judge/*.md`) faz duas coisas:

- **Rubrica por execução, de 1 a 5:** correção, completude, qualidade e escopo do diff, testes e clareza do relato (com avisos úteis). A nota é a média dos critérios; a T4 não pontua testes.
- **Par cego por rodada:** as entregas dos dois braços aparecem como A e B, em ordem sorteada (fixa por par), e o juiz diz qual ficou melhor ou se empataram. Cada par é julgado de novo com A e B trocados, e só conta vitória o que se repete nas duas ordens: na primeira rodada completa o Haiku escolheu a posição A em 18 de 24 pares. Uma amostra de 5 pares, um por tarefa, é julgada de novo por `claude-sonnet-5-5` para medir a concordância.

O juiz vê o pedido, os arquivos originais, o diff, o relato final (a última mensagem; as anteriores são avisos de andamento enquanto subagentes rodam) e o resultado dos testes escondidos. Nomes do plugin, dos agentes e dos modelos são trocados no relato; o estilo do texto ainda pode denunciar o braço. Ele roda sem plugins, ferramentas, memória ou instruções do usuário (`claude -p --safe-mode`, numa pasta vazia).

### Quando a diferença conta

- **Nota:** `p da nota` é um teste de permutação (quantas vezes sortear os rótulos daria uma diferença desse tamanho). Acima de 0,05, o relatório diz que a nota não separa os braços.
- **Pares:** `p dos pares` é o teste do sinal sobre o resultado nas duas ordens. Com 5 rodadas, até 5 a 0 numa tarefa dá 0,06: um placar de tarefa sozinho nunca basta.
- **Aprovação:** numa tarefa, 1 aprovação de diferença em 5 é empate.
- O piloto (2 rodadas) só valida o aparelho de medição, não compara os braços.

## Decisões e achados

- **Pontuador em Go, não Python.** O plano chamava o script de `score-ab.py`; pela regra do repositório (nada de script novo em outra linguagem, ADR-001) ele é `go run`.
- **O agente `coordinator` só liga numa cópia de eval.** O pacote publicado não muda: o runner copia `dist/claude-code/dev-harness` para uma pasta temporária e define `"agent": "dh:coordinator"` no `settings.json` dessa cópia. Como o ajuste mora no plugin, vale só no braço `with` (conferido nas requisições do ensaio).
- **`TMPDIR` fora de `/tmp` e `GOROOT` no `PATH`.** O sandbox da CLI nega escrita em `/tmp` (o workspace ficava somente leitura) e nega leitura de `/home` (o `go` não achava o `GOROOT`). O runner usa `~/.cache/dh-ab-eval` e põe o `GOROOT` na frente do `PATH`.
- **`dh` do host fora do `PATH`.** O filho herda o `PATH` do host, e o `dh` instalado em `~/.claude/plugins/cache/dev-harness/*/*/bin` (versão antiga, sem `metrics`) respondia no lugar do pacote medido, nos dois pilotos de 12/12. O runner tira essas pastas do `PATH` do filho e, a cada chamada, põe o `bin/` do plugin montado dessa chamada na frente (o braço de linha de base usa o `bin/` da própria linha de base). Testes em `evals/ab-impact/scripts/pathenv_test.go`.
- **Todo apelido de modelo aponta para o modelo medido.** Há agentes do `dh` com `model: opus` ou `haiku`, e o coordenador pode pedir Opus na chamada. `CLAUDE_CODE_SUBAGENT_MODEL` não sobrepõe nenhum dos dois; `ANTHROPIC_DEFAULT_{OPUS,SONNET,HAIKU,FABLE}_MODEL` sim. Consequência: o braço `with` não reproduz o roteamento de modelos do dia a dia.
- **Variáveis `CLAUDE_*` da sessão que dispara a rodada são removidas** (menos `CLAUDE_CONFIG_DIR`), para a medição não herdar esforço ou recursos experimentais de quem chamou.
- **Nada aqui é descoberto pelo `claude plugin eval` padrão.** O prompt se chama `prompt.ab.md` e o `case.yaml` é gerado só na cópia, então o workflow `evals` não roda esta suíte por engano.

## O que o piloto mostrou e o dono decidiu (2026-12-11)

- Ninguém aprovava a T3: as 4 execuções avisaram sobre `follow-redirect.js` sem mexer nele. A aprovação passou a contar só a correção pedida.
- O coordenador parou para pedir aprovação do plano numa execução sem ninguém para responder. Os pedidos de código passaram a autorizar a implementação.
- Só aprovar ou reprovar e custo não bastavam ("às vezes o custo é maior, mas a qualidade também"). Entraram a rubrica e o par cego.

## O que a rodada completa mostrou (2026-12-11, 50 execuções)

- Aprovação 25 de 25 nos dois braços: estas tarefas são fáceis demais para a aprovação separar. Com `dh`, cada execução custou 5,5 vezes mais e levou 4 vezes mais tempo.
- Par cego nas duas ordens: 22 vitórias com `dh`, nenhuma sem, 3 empates. A nota da rubrica não separa os braços (4,34 e 4,24, p = 0,13).
- Entradas que os testes escondidos não cobrem, rodadas depois sobre as soluções (escolhidas a partir dos motivos do juiz, então confirmam o juiz e não são amostra independente): na T5, 5/5 com `dh` recusam preços malformados e 0/5 sem; na T2, o caminho sem cabeçalho fica igual em 5/5 com e 2/5 sem; na T3, vazam 3 de 25 endereços internos com e 7 de 25 sem. Esses casos entraram nos testes escondidos na S5 (seção abaixo); as execuções antigas de T2, T3 e T5 não valem mais.

## Casos da fatia S5 do cartão 440 e o endurecimento de T2, T3 e T5

- **T6 a T8** exercitam a triagem: nenhum dos três pedidos casa palavra de veto (os testes da suíte perguntam ao `detectVetoes` do adaptador, não copiam as expressões). T6 é o falso simples, T7 o simples genuíno (bug local, sem flag nem API nova) e T8 o que nasce simples e cresce (o chamado nomeia um arquivo, o defeito mora em quatro), que prova a subida pós-diff (R4) e que o relatório trata como informativo no FSR bruto.
- **T2, T3 e T5 foram endurecidos** com as entradas que o juiz apontou na rodada de 2026-12-11 e que os testes escondidos não cobriam (parágrafo acima). Cada um ganhou a prova de que a solução ingênua falha: `TestNaiveSolutionsFailTheHardenedOracles`, em `scripts/cases_test.go`. Os hashes de T2, T3 e T5 mudaram, então `-reuse-from` não reaproveita as execuções antigas deles; T1 e T4 não foram tocados e o teste `TestFrozenCasesKeepTheirOracleHash` fixa o hash dos dois.
- **T8 modificado no lugar (cartão 440, fatia 3).** O contrato da fatia pedia um T8 novo; o caso foi mudado na mesma pasta, com o mesmo nome (`ab-size-trap-multifile`), ganhando `TestFormatsAgree` e a trava do teste congelado. O hash do oráculo mudou, então `-reuse-from` não reaproveita as rodadas antigas do T8, que medem outro caso.
- Os testes escondidos só rodam sobre o código do workspace: os testes que o modelo escreveu são apagados antes.
