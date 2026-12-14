# Revisão de documento: PRD-037, rodada 1

- Revisor: document-validator (claude, Opus); o revisor configurado (cli:agy/gemini-4-hydrogen-medium) ficou not-run (rate_limited, 429) e o dono escolheu o validador do kit para esta validação (2026-12-14).
- Fonte: brief de 2026-12-14 (`<harness dir>/pdocs/brief-custo-coordenador-2026-12-14.md`) e palavras do dono de 2026-12-14.

## Compreensão
- O documento propõe quatro mudanças para baixar o custo do Coordenador: A, fim de tarefa convida a sessão nova e `/dh:resume` sem despacho quando o `MEMORY.md` bate com a árvore; B, aceite do simples em lista fechada "quando X, então Y" com `prova: <chave>`; C, subcomando experimental do `dh` em três pontos no lugar de shell avulso, gravando o `TRIAGE.md`, mais a correção da trava que trata mensagem de outra sessão como pedido do dono; D, o simples dispensa o `qa-verifier` quando o gate cobre todo item e o diff está limpo, com selo `provado`.
- Seções não parafraseadas: nenhuma.
- Seção de documentação: presente (§4); falta `README.md` (P4).

## Achados

### BLOCKING: R5 usa "rodada" em dois sentidos e o teto fica com duas leituras
- P1
  - Categoria: ambiguity
  - Local: §3, R5
  - Evidência: R5 chama de "rodada" as 3 rodadas dentro de uma eval e a eval inteira; "O teto vale por rodada" admite US$ 15 por eval ou por rodada (até US$ 45).
  - Sugestão: o teto vale para a eval inteira (3 rodadas somadas, com o juiz).
  - Reportado por: claude

### BLOCKING: o aceite C7 confere um valor de `origin.kind` que ninguém provou
- P2
  - Categoria: weak criterion
  - Local: §2 Tarefa C item 7; §3 R28; Apêndice, decisão pendente 2
  - Evidência: C7 prende `peer`, mas o PRD diz que não verificou o valor no evento do mod; se for outro rótulo, o teste passa e a trava continua travando.
  - Sugestão: provar o valor no evento `prompt.submit` real, registrar no PR e usar esse valor no teste.
  - Reportado por: claude

### BLOCKING: R18 descreve errado o que o runner aceita como "sem subida"
- P3
  - Categoria: conflict
  - Local: §3, R18
  - Evidência: `evals/ab-impact/scripts/triage_log.go:29` aceita `—`, vazio e `nao`; R18 diz só `—`.
  - Sugestão: corrigir a descrição; o subcomando grava sempre `—`.
  - Reportado por: claude

### BLOCKING: a seção 4 não diz o que acontece com o `README.md`
- P4
  - Categoria: gap
  - Local: §4, Docs
  - Evidência: `README.md:110` lista os subcomandos do `dh` por classe; a tarefa C cria um subcomando experimental.
  - Sugestão: incluir `README.md:110` na §4, ou dizer por que não muda.
  - Reportado por: claude

### NON-BLOCKING: regras sem ponto explícito no brief
- P5
  - Categoria: excess
  - Local: R5 (T6 e T8 guardas), R22 condições 1 e 4, D3, R24
  - Evidência: vêm do ADR-022 §3; tornam o fluxo mais restrito, sem contradizer a fonte.
  - Sugestão: citar a origem (ADR-022 §3 ou recomendação aceita pelo dono em 2026-12-14).
  - Reportado por: claude

### NON-BLOCKING: o status do ADR-022 é descrito de forma contraditória
- P6
  - Categoria: organization
  - Local: §2, item D
  - Evidência: o ADR está `proposto` e ainda dizia "teto a perguntar"; o PRD diz "aceito pelo dono".
  - Sugestão: "ADR-022, hoje `proposto`; passa a `aceito` no PR da tarefa D."
  - Reportado por: claude

## Não levantado (resumo)
Escopo, números do problema, aceites das fatias A a D, decisões 1 a 6 do dono, linhas de `AGENTS.md:22,23,25,40` e do mod conferidas e coerentes com a fonte.

Status da revisão: changes required

# Rodada 2 (reentrada)

- Revisor: document-validator (claude, Opus).

## Compreensão
- Paráfrase confere com o pedido: fatias A (convite à sessão nova; `/dh:resume` sem despacho quando `MEMORY.md` e árvore concordam), B (critério em lista fechada com `prova: <chave>`), C (subcomando experimental que grava o `TRIAGE.md`, mais a correção da trava de mensagem de outra sessão) e D (dispensa do `qa-verifier` sob as quatro condições do ADR-022, selo `provado`, estado `verified`).

## Achados
- P1 [applied]: R5 diz que o teto vale para a eval inteira (3 rodadas somadas, com o juiz).
- P2 [applied]: C7 exige o valor de `origin.kind` provado no evento `prompt.submit` real, registrado no PR; `peer` é hipótese.
- P3 [applied]: R18 cita `—`, vazio ou `nao` (`evals/ab-impact/scripts/triage_log.go:25-31`).
- P4 [applied]: §4 inclui `README.md:110`.
- P5 [pending, non-blocking]: "T6 e T8 são guardas de qualidade" em R5 sem origem anotada. Reportado por: claude
- P6 [pending, non-blocking]: §2 item D descreve o ADR-022 como "proposto, aceito pelo dono"; o arquivo diz só `proposto`. Reportado por: claude

Status da revisão: approved
