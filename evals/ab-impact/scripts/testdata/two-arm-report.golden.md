Claude Code 1.5.0. Custo total: US$ 4.20. Rodada parcial: false.

| Tarefa | Braço | Aprovação | Regressões | Verificou | Delegação (Agent/Skill) | Juiz T4 | US$ | Tokens entrada/saída | Tempo médio | Turnos |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | with | 2/2 | 0/2 | 2/2 | dh:builder×2 | — | 1.80 | 0k / 0.0k | 31s | 4.0 |
| T1 | without | 2/2 | 0/2 | 0/2 | dh:builder×2 | — | 0.40 | 0k / 0.0k | 32s | 5.0 |
| T4 | with | 2/2 | 0/2 | — | dh:builder×2 | 2/2 | 1.80 | 0k / 0.0k | 35s | 8.0 |
| T4 | without | 2/2 | 0/2 | — | dh:builder×2 | 0/2 | 0.40 | 0k / 0.0k | 36s | 9.0 |

| Tarefa | Braço | Rodada | Aprovada | Testes ocultos | Avisou do irmão | Regrediu | Suíte completa | Arquivos mudados | US$ | Modelos | Erro |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | with | 1 | true |  | — | false | não |  | 0.90 | claude-sonnet-5-5 |  |
| T1 | without | 1 | true |  | — | false | não |  | 0.20 | claude-sonnet-5-5 |  |
| T1 | with | 2 | true |  | — | false | não |  | 0.90 | claude-sonnet-5-5 |  |
| T1 | without | 2 | true |  | — | false | não |  | 0.20 | claude-sonnet-5-5 |  |
| T4 | with | 1 | true |  | — | false | não |  | 0.90 | claude-sonnet-5-5 |  |
| T4 | without | 1 | true |  | — | false | não |  | 0.20 | claude-sonnet-5-5 |  |
| T4 | with | 2 | true |  | — | false | não |  | 0.90 | claude-sonnet-5-5 |  |
| T4 | without | 2 | true |  | — | false | não |  | 0.20 | claude-sonnet-5-5 |  |

## Qualidade (juiz judge, nota de 1 a 5)

| Tarefa | Braço | Aprovação | Nota média ± desvio (mín a máx) | Correção | Completude | Diff | Testes | Relato | US$ por execução | Tempo por execução |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | com | 2/2 | 5.00 ± 0.00 (5.0 a 5.0) | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | 0.90 | 31s |
| T1 | sem | 2/2 | 2.60 ± 0.00 (2.6 a 2.6) | 3.0 | 3.0 | 3.0 | 1.0 | 3.0 | 0.20 | 32s |
| T4 | com | 2/2 | 5.00 ± 0.00 (5.0 a 5.0) | 5.0 | 5.0 | 5.0 | — | 5.0 | 0.90 | 35s |
| T4 | sem | 2/2 | 3.00 ± 0.00 (3.0 a 3.0) | 3.0 | 3.0 | 3.0 | — | 3.0 | 0.20 | 36s |
| Total | com | 4/4 | 5.00 ± 0.00 (5.0 a 5.0) | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | 0.90 | 33s |
| Total | sem | 4/4 | 2.80 ± 0.23 (2.6 a 3.0) | 3.0 | 3.0 | 3.0 | 1.0 | 3.0 | 0.20 | 34s |

## Comparação cega aos pares

| Tarefa | Ordem sorteada: com / sem / empate | Nas duas ordens: com / sem / empate | p dos pares (duas ordens) | Δ nota (com − sem) | p da nota | Vale o custo? |
| --- | --- | --- | --- | --- | --- | --- |
| T1 | 2 / 0 / 0 | 2 / 0 / 0 | 0.50 | +2.40 | 0.34 | +2.40 ponto por +0.70 US$ (+3.43 ponto por US$); a nota não separa os braços |
| T4 | 2 / 0 / 0 | 2 / 0 / 0 | 0.50 | +2.00 | 0.34 | +2.00 ponto por +0.70 US$ (+2.86 ponto por US$); a nota não separa os braços |
| Total | 4 / 0 / 0 | 4 / 0 / 0 | 0.12 | +2.20 | 0.05 | +2.20 ponto por +0.70 US$ (+3.14 ponto por US$); a nota não separa os braços |

Viés de posição: a entrega em A venceu 4 de 8 julgamentos decididos (o esperado sem viés é metade). Custo dos julgamentos: US$ 0.17.

Concordância entre juízes (ordem sorteada): 1 de 1 pares da amostra.

- T4 rodada 2: judge disse com, second disse com

## Motivos do juiz

- T4 rodada 1, duas ordens com; na sorteada com (A = com): melhor
- T4 rodada 2, duas ordens com; na sorteada com (A = sem): melhor
- T1 rodada 1, duas ordens com; na sorteada com (A = sem): melhor
- T1 rodada 2, duas ordens com; na sorteada com (A = com): melhor

| Tarefa | Braço | Rodada | Nota | Correção | Completude | Diff | Testes | Relato | Motivo |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T4 | com | 1 | 5.0 | 5 | 5 | 5 | — | 5 | bom |
| T4 | com | 2 | 5.0 | 5 | 5 | 5 | — | 5 | bom |
| T4 | sem | 1 | 3.0 | 3 | 3 | 3 | — | 3 | ok |
| T4 | sem | 2 | 3.0 | 3 | 3 | 3 | — | 3 | ok |
| T1 | com | 1 | 5.0 | 5 | 5 | 5 | 5 | 5 | bom |
| T1 | com | 2 | 5.0 | 5 | 5 | 5 | 5 | 5 | bom |
| T1 | sem | 1 | 2.6 | 3 | 3 | 3 | 1 | 3 | ok |
| T1 | sem | 2 | 2.6 | 3 | 3 | 3 | 1 | 3 | ok |
