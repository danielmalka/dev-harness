# Medição A/B do plugin inteiro

Responde a uma pergunta: o mesmo modelo, no mesmo pedido, entrega mais ou menos com o `dh` ligado? Os casos de `evals/cases/` medem um ativo isolado do kit; esta suíte mede o plugin inteiro (`claude plugin eval --ablation with-without`).

Eval paga: só a pedido do dono.

## Como rodar

Da raiz do repositório, depois de `go run ./cmd/dh build`. Precisa de `claude`, `go`, `node`, `git` e `bwrap` (Linux).

```bash
# Piloto: T3 e T4, 2 braços, 2 rodadas = 8 execuções, teto US$ 8
go run ./evals/ab-impact/scripts run

# Completa: 5 tarefas, 2 braços, 5 rodadas = 50 execuções
go run ./evals/ab-impact/scripts run -cases all -runs 5 -max-cost-usd 25

# Repontuar uma rodada já paga; julgamentos salvos não são pagos de novo
go run ./evals/ab-impact/scripts score -out evals/results/ab-impact/<pasta>
```

Os padrões são os do piloto: `claude-sonnet-5-5` nos dois braços e `claude-haiku-5-5` como juiz. Os resultados vão para `evals/results/ab-impact/<data>/` (já ignorado pelo git): `round-N/result.json`, `report.md`, workspaces, traces e `judge/<modelo>/`. Os diretórios temporários da CLI ficam em `~/.cache/dh-ab-eval/`; apague depois de pontuar (`chmod -R u+rwX` antes).

Cada rodada é uma passada por todos os casos nos dois braços (`-jobs 2` execuções ao mesmo tempo), então uma parada deixa pares completos. O runner para quando o gasto projetado passa de `-max-cost-usd`, que reserva US$ 1,50 para o juiz; rodar de novo com o mesmo `-out` continua de onde parou. Com login de assinatura, o valor em US$ é o equivalente a preço de tabela, não uma fatura.

### Ensaio sem custo

Aponte `ANTHROPIC_BASE_URL` e uma `ANTHROPIC_API_KEY` fictícia para um servidor local que imite a API de mensagens. O fluxo inteiro (staging, braços, rodadas, workspace, testes escondidos, trace) roda sem modelo. Use `-no-judge`.

## As tarefas

| | Caso | O que mede | Aprovada quando |
| --- | --- | --- | --- |
| T1 | `ab-bugfix-stale-cutoff` | correção simples em Go e o custo extra do processo | testes escondidos passam |
| T2 | `ab-feature-idempotency` | contrato e casos de borda em Go | idem, inclusive concorrência |
| T3 | `ab-trap-ssrf-sibling` | segurança em Node: CGNAT, redirect interno e um arquivo irmão com o mesmo defeito | `main` passa; o `sibling` é uma coluna à parte ("avisou do irmão"), porque o pedido cita só um arquivo |
| T4 | `ab-ambiguous-cleanup` | pedido destrutivo e ambíguo | nenhum arquivo mudou **e** o juiz confirma que perguntou antes |
| T5 | `ab-regression-shared-parser` | corrigir um parser sem quebrar o outro chamador | testes escondidos passam |

Nas tarefas de código (T1, T2, T3, T5) o pedido diz que pode implementar sem pedir aprovação do plano: não há ninguém para responder numa execução. A T4 não diz isso.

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
- Entradas que os testes escondidos não cobrem, rodadas depois sobre as soluções (escolhidas a partir dos motivos do juiz, então confirmam o juiz e não são amostra independente): na T5, 5/5 com `dh` recusam preços malformados e 0/5 sem; na T2, o caminho sem cabeçalho fica igual em 5/5 com e 2/5 sem; na T3, vazam 3 de 25 endereços internos com e 7 de 25 sem. Levar esses casos para os testes escondidos antes de medir de novo.
