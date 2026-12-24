# ADR-015 · Classificação das regras do `AGENTS.md`: inegociável aqui, consulta no dono

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-03 |
| Decisor | Daniel Malka (cartão 313, decisões 1 a 8 de 2026-12-03) |
| Origem | classificação das regras do `AGENTS.md`, v1.1, aprovada pelo Validador (`dev-harness-simplificacao/classificacao-regras.html`) |
| Reversibilidade | barata: texto do `AGENTS.md` e dos ativos donos, sem código |
| Relação | estende o ADR-003 (kit enxuto) e o ADR-012 (histórico das regras); o ADR-014 é a decisão de worktree que nasceu desta classificação |

## 1. Contexto

- Pergunta: o que o `AGENTS.md` do kit deve guardar, e como essa lista muda sem perder regra?
- Forças: o `AGENTS.md` é relido em toda sessão e chegou a 26.020 bytes; boa parte era detalhe que só um comando ou uma skill usa; o `FACTS.md` recusa decisão do dono e repetição do `AGENTS.md` (`internal/harness/facts.go`, `facts-curation`); o kit roda no modo `global`, e o que ficasse só no harness dir sumiria em outro clone.

## 2. Opções consideradas

| Dimensão | A · inegociável no `AGENTS.md`, consulta no ativo dono | B · manter tudo no `AGENTS.md` | C · consulta no `FACTS.md` (12ª categoria) |
|---|---|---|---|
| Custo por sessão | baixo (cerca de 8 KB) | alto (26 KB) | baixo |
| Risco de perder regra | baixo: nada sai antes de existir no destino | nenhum | médio: o arquivo some em outro clone |
| Código a mudar | nenhum | nenhum | `facts.go`, `dh facts check`, curador e quatro testes |

## 3. Decisão

- Escolhida: A.
- Classe das regras: o que fica no `AGENTS.md` é inegociável; o resto é consulta. Uma regra mista mantém o núcleo no `AGENTS.md`, com um ponteiro para o detalhe (decisão 4).
- Destino da consulta: a skill ou o comando dono e, para decisão do dono, um ADR; o `FACTS.md` fica só para fato de código (decisão 1). Regra do kit nunca fica só no harness dir (decisão 2).
- Versionar o harness dir é decisão do time; o kit não exige (decisão 3).
- Consultar `RISKS.md` e `FACTS.md` só nos gatilhos da regra nova: planejar, decidir arquitetura, corrigir área sensível ou escolher entre regras (decisão 5). A regra chega aos projetos pela linha `Riscos do projeto:`, que o `/dh:setup` escreve só com o sim do dono (decisão 6).
- R12 (licença), R16 (extensão VS Code) e R31 (relatório de deriva) saem sem ponteiro (decisão 7).
- Limpeza de worktree: ADR-014 (decisão 8).
- Motivo decisivo: o agente lê o inegociável em toda sessão e o detalhe só quando a tarefa pede, sem perder regra.
- Descartadas: B, porque é o excesso que motivou o cartão; C, porque põe regra num arquivo fora do repositório e muda código e testes para isso.

### Como a lista continua viva

- Quem decide: só o dono. Agente, curador ou `/dh:dream` propõem; nenhum muda a classe de uma regra sozinho.
- De onde vêm as propostas: `/dh:dream`, incidente no `RISKS.md` ou fato contradito.
- Quando sobe para inegociável: um agente errou porque não consultou (vira incidente no `RISKS.md`), ou o erro custa caro e não há mod nem teste que o barre.
- Quando desce para consulta: um mod, um teste ou o `dh validate` passou a impor a regra, ou ela só vale dentro de um comando ou de uma skill.
- Onde fica registrado: uma linha nova na tabela "Registro de mudanças" abaixo (data, regra, de, para, motivo, quem decidiu), o `CHANGELOG.md` da versão e a própria linha do `AGENTS.md`.
- Ordem: nenhuma regra sai do `AGENTS.md` antes de existir no destino.

## 4. Consequências

- Fica mais fácil: o `AGENTS.md` cai de 26.020 para 8.216 bytes; cada detalhe tem um dono.
- Fica mais difícil: quem precisa do detalhe segue o ponteiro; a manutenção tem de conferir o destino antes de cortar.
- Dívida assumida: a classificação é prosa; nenhum teste confere que um ponteiro do `AGENTS.md` ainda aponta para um texto existente, além dos seis literais que os testes já fixam.
- Contratos afetados: `AGENTS.md`; os destinos das 8 migrações (`context-handoff`, `harness-authoring`, ADR-001, ADR-007, `external-clis`, `.commands/plan-loop.md`, `doc-template-html`, `docs-guide`, `implementation-planning`, `harness-maintainer`); `.commands/setup.md` e `project-onboarding` (linha `Riscos do projeto:` e versionamento).

## 5. Validação

- Check que prova que funciona: `go test ./...` (os literais de `r17_rules_test.go`, `rotulos_test.go` e `preparar_contract_test.go`), `dh validate .` e a tabela regra a regra do cartão 313, com o destino de cada trecho movido.
- Sinal de que está falhando: um agente erra por uma regra que só estava na consulta; um ponteiro do `AGENTS.md` aponta para texto que não existe.

## 6. Estado inicial (2026-12-03)

`I` = inegociável, fica no `AGENTS.md`; `M` = núcleo no `AGENTS.md` mais ponteiro; `C` = consulta, sai do `AGENTS.md`. R = ordem da regra na classificação v1.1.

| R | Tema | Classe | Detalhe em |
|---|---|---|---|
| R1 | Idioma do kit | M | ADR-011; `internal/kit/legacy_markers.go` |
| R2 | Idioma de commit e comentário | I | — |
| R3 | Regras de escrita do PRD | C | `requirements-discovery` |
| R4 | Rótulos lidos por outros arquivos | M | `docs/glossario.md` §7; `rotulos_test.go` |
| R5 | Memória e trava de hash | M | `context-handoff`; `runtime-guard`; `coordinator.md` |
| R6 | Arquivo de fatos | M | `coordinator.md` (Arquivo de fatos); `facts-curation`; `.commands/setup.md` |
| R7 | Trava de `gh` | M | `gh-guard.ts`; ADR-005; PRD-027; `release-manager.md`. 2026-12-05: a regra de publicação muda de "só o `release-manager` publica" para "o Coordenador, na sessão principal, faz push, PR, merge e tag; o `release-manager` fica para release de verdade (notas, GitHub release, pacote, deploy)"; a trava do mod não muda (decisão do dono) |
| R8 | Clonar repositório remoto | I | — |
| R9 | Mod antes de hook de comando | C | `harness-authoring` |
| R10 | Premissa de limpeza | I | — |
| R11 | Conflito de regras | I | — |
| R12 | Licença MIT | C | `LICENSE`; `validate_test.go` |
| R13 | Fontes canônicas | I | — |
| R14 | Runtime Go e binários | M | ADR-001; ADR-005; ADR-006 |
| R15 | Harness dir e `harness-path` | M | ADR-007; `.commands/setup.md`; `project-onboarding`; `doc-template-html/references/types.md` |
| R16 | Extensão VS Code | C | PRD-001; PRD-013 |
| R17 | Verificação e tetos | M | `coordinator.md`; ADR-004; ADR-009 |
| R18 | Eval paga só a pedido | I | — |
| R19 | Modelo de ameaça | I | — |
| R20 | Prova de clone limpo | I | — |
| R21 | Tag ao fim do trabalho | I | — |
| R22 | Limpeza de worktree | I | ADR-014; `coordinator.md` item 9; `.commands/build.md` |
| R23 | Revisão por CLI externa | M | `external-clis` |
| R24 | `REVIEW.md` e caminho crítico | M | PRD-026; `coordinator.md` item 9; `.commands/setup.md` |
| R25 | CLI planejadora | C | `.commands/plan-loop.md`; `external-clis` |
| R26 | CLI em clone descartável | M | ADR-008; RISK-002; `.commands/build.md` |
| R27 | Pasta `.worktrees/` | M | ADR-008 D1; `.commands/build.md`; `.commands/setup.md` |
| R28 | Documentação | M | `doc-template-html`; `docs-guide` |
| R29 | PRD e tickets | C | `templates/TASK.md`; `implementation-planning`; `harness-maintainer`; `coordinator.md` |
| R30 | Pacote de contexto da revisão | M | `coordinator.md` |
| R31 | Relatório de deriva | C | `drift-report`; `.commands/review.md` |
| R32 | Agentes e contagens | M | `internal/kit/validate.go`; `docs-guide` |
| R33 | `/dh:dream` | C | `.commands/dream.md`; a frase "proposta só vira regra com o dono" sobe para a regra de classe |
| R34 | Escopo do Coordenador | M | `coordinator.md` (Escopo de orquestração). 2026-12-05: o Coordenador passa a ler e checar sozinho quando é barato (arquivo conhecido, grep pontual, comando somente leitura e rápido); exploração, build, suíte e revisão seguem em subagentes. Motivo: cota; numa sessão um scout gastou cerca de 103 mil tokens e um verificador cerca de 57 mil para medir bytes que um `wc -c` dava. Sem ADR novo (decisão do dono, cartão 368). 2026-12-05 (fatia 2): o limite de leitura própria ganha números (arquivo até ~8 KB, saída por `head -n 40`, comando até ~10 s), a checagem do Coordenador nunca conta como `verified`, `REPO-MAP.md`, `FACTS.md` e `review_guide` ficam fora da leitura própria, e a tarefa pequena (até ~3 arquivos e ~80 linhas, sem área sensível) segue o fluxo enxuto: 1 `builder`, 1 `qa-verifier`, 1 revisor, sem planejador, descoberta, validador de documento nem `docs-guide` (decisão do dono). 2026-12-05 (fatia 3): a tarefa pequena reclassifica para o fluxo completo se o diff real passar do critério, mantém o roadmap e o `<pdocs>/index.html` em dia e ainda passa pelo ok do dono antes da primeira edição; o pedido explícito de `/dh:plan` ou `/dh:discover` vence o atalho; o passo a passo de lane e de modo sai do corpo do `builder` para as skills da lane (decisão do dono). 2026-12-05 (ADR-018): a escrita própria do Coordenador passa do limite de 5 linhas à escrita trivial de texto (texto não executável, até 3 arquivos e 30 linhas, sem tema de risco nem documento de contrato), inclusive as escritas do `/dh:setup`; o aviso do mod não muda (decisão do Malka); 2026-12-11 (ADR-020): o fluxo enxuto da tarefa pequena é substituído pelo roteamento por nível (skill `triage`: o simples dispensa o revisor); o texto das fatias 2 e 3 acima descreve o que valia até então |
| R35 | `AGENTS.md` canônico | I | — |
| Nova | Consultar riscos e fatos nos gatilhos | I | `coordinator.md`; linha `Riscos do projeto:` do `/dh:setup` |
| Nova | Classe das regras e lista viva | I | este ADR |
| Nova | Contrato da 1.0 | M | `docs/contrato.md`; ADR-017; `internal/kit/contrato_test.go`. A regra "o contrato muda no mesmo PR; quebra só numa 2.0" é proposta do Cinza, aceita pelo Malka em 2026-12-05 |
| Nova | Conferência cega e portabilidade | I | ADR-021; skill `triage`; `qa-verifier.md` (Modo cego). Decisões do dono de 2026-12-13 |

## 7. Registro de mudanças

| Data | Regra | De | Para | Motivo | Quem decidiu |
|---|---|---|---|---|---|
| 2026-12-03 | todas | — | estado inicial da §6 | classificação do cartão 313 | Daniel Malka |
| 2026-12-05 | Contrato da 1.0 | — | M | a superfície da 1.0 congela (cartão 374, F3; ADR-017) | proposta do Cinza, aceita pelo Malka em 2026-12-05 |
| 2026-12-13 | Conferência cega e portabilidade | — | I | pacote cego do `dh` e selo graduado (cartão 440; ADR-021) | Daniel Malka |
| 2026-12-24 | R7 | M | M | KIT-E5: o agente `release-manager` saiu; release de verdade passa ao Coordenador, com autorização do dono, e a trava de `gh` e de push vale para todo subagente `dh:*`, sem exceção (emenda no ADR-005). A linha R7 da §6 fica como registro | Daniel Malka |
| 2026-12-24 | R25 (CLI planejadora) | C | removida | KIT-E5: o `/dh:plan-loop` saiu do kit | Daniel Malka |
| 2026-12-24 | R33 (`/dh:dream`) | C | removida | KIT-E5: o `/dh:dream` saiu do kit; "proposta só vira regra com o dono" continua na regra de classe | Daniel Malka |
| 2026-12-24 | Congelamento desde a v2.4.0 | — | I | KIT-E5: até 2027-01-31 só correção de defeito; exceção só com o ok do dono | Daniel Malka |

## 8. Referências

- `docs/adr/ADR-003-kit-enxuto.md`, `docs/adr/ADR-012-historico-das-regras.md`, `docs/adr/ADR-014-limpeza-de-worktree.md`
- `internal/kit/r17_rules_test.go`, `internal/kit/rotulos_test.go`, `internal/kit/preparar_contract_test.go`
