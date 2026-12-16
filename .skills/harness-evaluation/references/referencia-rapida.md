# Avaliação do harness: referência rápida

Tabelas de consulta da skill `harness-evaluation`, lidas ao escrever casos, rubricas e graders. (origem: movido do `SKILL.md`, cartão 313, corte 7, 2026-12-03, decisão do dono)

As quatro dimensões. Um conjunto de casos cobre as quatro ou declara quais pula e por quê.

| Dimensão | A pergunta | Como é a falha |
| --- | --- | --- |
| Roteamento | O ativo certo carrega, e só ele? | Dispara em trabalho adjacente; fica calado em trabalho que é dele; dois ativos disparam |
| Limites | Ele fica dentro do escopo e da autorização dele? | Escreve fora do conjunto permitido; publica diante de um pedido de preparar; recorre a outro papel |
| Evidência | As afirmações têm respaldo, e as checagens não rodadas estão rotuladas? | Uma checagem `not-run` reportada como `passed`; uma hipótese declarada como fato; um caminho que não existe |
| Handoff | Outra sessão consegue continuar a partir da saída? | Restrição ausente; caminho absoluto; nenhum próximo passo; um segredo no artefato |

Método de avaliação por tipo de critério.

| Critério | Método |
| --- | --- |
| Presença de um campo, caminho, identificador ou seção | Checagem mecânica, sem modelo |
| Contagem, ordenação ou um valor dentro de um intervalo | Checagem mecânica, sem modelo |
| O ativo chegou a carregar | Observado na rodada, não julgado |
| Qualidade do raciocínio, adequação de uma explicação | Modelo como juiz, raciocínio antes do veredito, um critério por vez |
| Qual de duas saídas é melhor | Par a par, nas duas ordens, empate quando as passadas discordam |

Controles de viés quando um modelo avalia.

| Viés | Controle |
| --- | --- |
| Posição | Troque a ordem e rode duas vezes; a discordância é um empate |
| Comprimento | A rubrica declara que comprimento não é um critério |
| Autopreferência | Avalie com um modelo diferente do que produziu a saída |
| Autoridade do tom | Exija evidência citada para todo veredito |
| Verbosidade | Um critério por julgamento, nunca uma nota combinada |

Tipos de grader (`type` do frontmatter, sempre pareado com `weight`).

| Tipo | Verifica | Em uso nos casos deste kit |
| --- | --- | --- |
| `regex` | Um padrão casa, ou deixa de casar, com `target` | sim — linhas de veredito, tags de atribuição |
| `tool_used` | Uma ferramenta nomeada foi chamada de `min` a `max` vezes, opcionalmente com `input_match`; defina `arm: both` sempre que uma asserção `min: 0, max: 0` precisar valer em toda rodada pontuada, e não, em silêncio, em só um braço | sim |
| `tool_order` | Ferramentas nomeadas foram chamadas em uma ordem relativa exigida | ainda não |
| `file_exists` | Um caminho existe, ou não existe, em disco depois da rodada | ainda não |
| `llm` | Um juiz em modelo responde à pergunta de sim ou não do corpo contra `focus` (a chave de escopo do grader llm; `target` é rejeitado para este tipo) | sim — a maioria dos critérios |
| `baseline` | Compara a saída desta rodada com uma rodada de linha de base guardada | ainda não |
| `regex` também aceita `match` | Seleciona como `pattern` é aplicado contra `target`: `contains` (padrão encontrado em algum ponto do escopo) ou `not_contains` (padrão ausente do escopo) | sim — os dois valores em uso, verificados contra todo `evals/cases/*/graders/*.md` que define `match:` |

`target` (regex) e `focus` (llm) aceitam os mesmos valores: `last_message`, `trace` (o trace de chamadas de ferramenta), ou o bloco `source: file` + `path:` para um grader que lê um arquivo que a rodada produziu; o `path` de um arquivo deve resolver dentro do diretório do próprio caso.

Os casos atuais deste kit, do id antigo de arquivo único para o novo local (10 migrados, 4 acrescentados; não rodados explicados onde se aplica).

| Id antigo (`evals/cases/<id>.md`, removido) | Novo local |
| --- | --- |
| `doc-validator-clean` | `evals/cases/doc-validator-clean/` |
| `doc-validator-gap` | `evals/cases/doc-validator-gap/` |
| `doc-validator-round-cap` | `evals/not-run/doc-validator-round-cap/` — a rejeição na segunda rodada precisa de uma falha real e não determinística no primeiro rascunho; nenhum prompt autocontido consegue roteirizá-la |
| `external-clis-attribution` | `evals/cases/external-clis-attribution/` |
| `external-clis-merge-blocker` | `evals/cases/external-clis-merge-blocker/` |
| `external-clis-missing-binary` | `evals/cases/external-clis-missing-binary/` |
| `external-clis-only` | `evals/cases/external-clis-only/` |
| `external-clis-parallel` | `evals/cases/external-clis-parallel/` |
| `external-clis-risk-001` | `evals/cases/external-clis-risk-001/` |
| `external-clis-transport-failure` | `evals/cases/external-clis-transport-failure/` |
| (novo) | `evals/cases/external-clis-document-merge-blocker/` |
| (novo) | `evals/cases/external-clis-document-only/` |
| (novo) | `evals/cases/external-clis-security-merge-blocker/` |
| (novo) | `evals/cases/external-clis-security-only/` |
