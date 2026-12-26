# ADR-020 · Roteamento por nível de complexidade: investigação, perguntar, simples e completo

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-11 |
| Decisor | Daniel Malka (dono), decisões D1 a D12 do PRD do cartão 440 (v1.3) |
| Origem | cartão 440; medição do custo do fluxo completo em tarefas pequenas (T1 "com" custou 6,4x o "sem": 0,51 contra 0,08) |
| Reversibilidade | média: texto de agente, skill e comando mais um mod (`triage.ts`) e uma trava no `runtime-guard.ts`; a chave `triage: off` desliga tudo sem desfazer nada |
| Relação | supera em parte o ADR-003 (kit enxuto) e o ADR-009 (fluxo de build enxuto) no que deixavam a mudança pequena ao "fluxo enxuto"; supera em parte o ADR-018 só na cláusula de verificação em PR; o ADR-015 registra a mudança na R34; não muda o ADR-005, o ADR-017 nem o contrato 1.0 |

## 1. Contexto

- Pergunta: como o Coordenador escolhe quanto trabalho um pedido merece, sem pagar o fluxo completo em tudo?
- Fato: o fluxo completo (plano, `builder`, `qa-verifier`, revisor) custa várias vezes o fluxo sem o kit numa mudança pequena. O "fluxo enxuto" (até ~3 arquivos e ~80 linhas, `builder`, `qa-verifier` e revisor) custava quase o mesmo que o completo.
- Fato: o ADR-018 deixa o Coordenador escrever texto trivial, mas exigia gate, `qa-verifier` e revisor quando a escrita virava PR.

## 2. Opções consideradas

A · manter o enxuto e acrescentar níveis acima e abaixo; B · quatro níveis, sem degrau do meio; C · decidir por modelo (um LLM extra classifica); manter como está.

## 3. Decisão

- Escolhida: B. Todo pedido recebe um de quatro níveis antes do primeiro despacho: `investigação`, `perguntar`, `simples`, `completo`. A regra mora na skill `triage`; o Coordenador a aplica.
- **O enxuto some.** Sem veto e dentro do orçamento do simples, o pedido vai a simples; acima do orçamento, a completo. Reavaliar um degrau do meio com o `TRIAGE.md` depois de 30 pedidos, se a faixa acima do teto passar de 15%.
- **Simples:** 1 `builder` e 1 `qa-verifier` cego, sem revisor. Vale sem veto V1 a V9, com no máximo 3 arquivos de produção e 40 linhas (texto: 2 arquivos e 40 linhas), sem lógica complexa. O verificador recebe só pedido original, critério de aceite, base e diff (modo cego do `qa-verifier`); o hash do brief vai para o registro.
- **Vetos V1 a V9** mandam a completo: segurança, dados, concorrência, contrato público e arquivo do kit, caminho crítico do `review_guide` (só o `qa-verifier` o lê), consumidor compartilhado, entrada malformada, infra e a frase de forçar completo. Na dúvida, completo.
- **Selo:** o simples sai "verificado", nunca "revisado". O estado do relatório continua `verified`, com o campo `nível: simples`; não há estado novo.
- **O dono manda:** "completo" vale sempre; "simples" vale mesmo contra um veto, com um aviso de uma linha e sem confirmação extra (D8). `triage: off` no `project.yaml` manda todo pedido de implementação a completo.
- **Quem decide, sem LLM extra:** o mod só proíbe "simples" (palavra de veto no pedido; tamanho ou veto no diff, e sobe, nunca desce). Quem classifica é o Coordenador, que grava a linha do `TRIAGE.md` antes de despachar o `builder`; sem a linha, o mod presume "simples" e exige o brief cego (a falha cai do lado do verificador, que custa menos que um completo sem necessidade).
- **Verificador que reprova:** 1 devolução ao `builder`, 2ª passagem por um verificador novo e cego; a 2ª reprovação sobe a completo sem perguntar.
- **Registro:** `<home>/metrics/<nome>/TRIAGE.md`, escrito só pelo Coordenador (`runtime-guard` bloqueia o subagente). Não grava o texto do pedido.
- **ADR-018:** permissões e limites não mudam. Muda só a verificação de texto trivial que entra num PR: gate verde, `qa-verifier` cego com a conferência de caminho crítico do item 9, sem revisor, selo "verificado".
- Descartadas: A, porque o degrau do meio custa quase o completo e dá mais um nível para o dono entender; C, porque um LLM extra gasta o que o nível pretende poupar.

> **Emenda de 2026-12-14 (ADR-022, PRD-037 D).** No nível simples, o `qa-verifier` cego deixa de ser sempre despachado: com as quatro condições do ADR-022 §3 (linha `SIMPLES` não forçada, `prova:` em todo item, gates com saída 0, diff limpo) ele é dispensado e o selo é `provado`, nunca "verificado". O V5 (caminho crítico) passa a ser lido também pelo `dh triagem depois`, da revisão base; o resto do §3 vale como está.

## 4. Consequências

- Fica mais fácil: pedido pequeno e sem veto custa 2 despachos em vez de 3 ou mais; o dono lê o nível numa linha.
- Fica mais difícil: o selo "verificado" é mais fraco que "verificado e revisado": ninguém revisa o código do simples. É o custo aceito do nível.
- Dívida assumida: os limites 3, 40 e 2 são escolha, não medida; a medição do cartão 440 os ajusta. A heurística de palavras do diff tem falso positivo aceito (sobe, nunca desce).
- Contratos afetados: o campo `nível` no relatório do Coordenador (fora da §5 do contrato); a chave `triage` do `project.yaml` (versão menor); a linha do `TRIAGE.md` na tabela do `<home>`.
- Onde a regra mora em prosa (para reverter ou rodar um `drift-report`): `AGENTS.md` (Verificação); `.agents/coordinator.md` (L17, L48, L49, L62, L73, L76, L77, L80, L116); `.agents/qa-verifier.md` ("Modo cego"); `.skills/triage/SKILL.md`; `.commands/build.md`, `plan.md`, `discover.md`, `document.md`, `auto.md`; `docs/glossario.md` §7; `docs/tutorial.html`; `adapters/claude-code/README.md`.

## 5. Validação

- Texto: `dh validate`, o teste que falha se sobrar "enxuto" como nível em `.agents/`, `.skills/` ou `.commands/` e os rótulos do glossário §7.
- Comportamento: a medição paga do cartão 440, só a pedido do dono.

## Emenda (2026-12-26, 2.4.5)

O mod não nega mais despacho por nível: saíram o brief cego obrigatório, a subida pelo diff no despacho e a negação de `dh triagem` em subagente. Fica o aviso de veto e de nível forçado na sessão. As regras continuam como instrução (skill `triage`), e o `dh triagem depois` segue acusando a subida. Decisão do dono, exceção ao congelamento.
