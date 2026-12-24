# PRD-044 · Automático mais solto, entrevista em rodadas e `dh version`

| Campo | Valor |
|---|---|
| Status | implementado na 2.3.0, em PR; aguarda a revisão do dono |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-23 / 2026-12-23 |
| Tickets | a definir |

## 1. Problema

Fato, por `.commands/auto.md` e `.agents/product-discovery.md`:

- O `/dh:auto` encerra a execução quando esgota as 2 rodadas de validação de documento.
- O `/dh:auto` entrega o lote inteiro em uma única PR, mesmo com partes independentes.
- A entrevista de descoberta faz uma pergunta por vez e pode terminar com decisão aberta.
- O `dh` não tem subcomando que imprima a versão do binário.

Decisão do dono (palavras dele): "cria o comando dh version". Ele marcou como "fazer" os outros três itens.

A versão passa a ser 2.3.0 pela regra do projeto: o ADR-017 pede versão minor para subcomando novo.

## 2. Solução

**Termos.** Grupo: conjunto de Tasks que funciona sozinho sobre a `main`. Contradição de produto: achado cuja correção exige mudar ou contrariar uma decisão do dono. Rodada de perguntas: uma mensagem com todas as perguntas que já podem ser respondidas.

- No `/dh:auto`, a segunda validação de documento não para a execução. O Coordenador manda corrigir, registra e segue.
- No `/dh:auto`, cada grupo vira uma PR. Grupos com dependência entre si formam um grupo só.
- A descoberta e o perfil `pm` entrevistam em rodadas com recomendação, até não sobrar decisão aberta.
- `dh version` imprime a versão do binário.

- Tela: não; a entrega é texto do kit e um subcomando de terminal.
- Mock: não se aplica: sem tela.
- Referências: skill `grill-me`, de Matt Pocock, licença MIT. Origem: a análise que o dono leu e aprovou; o kit já cita `grilling` nas fontes de `requirements-discovery`. URL, sha e data: referência não buscada, porque o mod negou `gh api` ao subagente. Comportamento aproveitado: rodadas com recomendação até fechar as lacunas. Diferença: o kit escreve texto próprio em pt-BR.

### Aceite

- Quando a segunda validação devolver `changes required` no `/dh:auto`, o Coordenador manda corrigir os achados, registra-os e inicia a etapa seguinte. [requirement]
- Quando um achado for contradição de produto, o `/dh:auto` para e pergunta ao dono. [requirement]
- Quando o plano tiver 2 grupos independentes, o `/dh:auto` abre 2 PRs. [requirement]
- Quando houver dependência entre todas as Tasks, o `/dh:auto` abre 1 PR. [requirement]
- Quando a descoberta tiver 3 perguntas já respondíveis, ela envia as 3 numeradas na mesma mensagem, cada uma com recomendação. [requirement]
- Quando restar decisão aberta, a descoberta não declara o resumo concluído. [requirement]
- Quando alguém rodar `dh version`, o `dh` imprime `2.3.0` em uma linha e sai com 0. [requirement]
- Quando alguém rodar `dh version` com argumento extra, o `dh` mostra o uso no stderr e sai com 1. [suggestion]

## 3. Regras

- R1 As regras R2 a R6 e R17 a R19 valem só no `/dh:auto`; os outros comandos não mudam. (premissa)
- R2 Após a segunda validação, o Coordenador não deve despachar uma terceira.
- R3 O Coordenador deve registrar no `MEMORY.md` e no `<documento>.review.md` cada achado da segunda validação e o destino dele.
- R4 Após a segunda validação, o `/dh:auto` só para com contradição de produto. As outras paradas obrigatórias de `auto.md` continuam.
- R5 Cada PR deve cumprir, sozinha, os gates atuais: QA, revisão de código, CI verde, caminho crítico e autorizações (3) a (6) do questionário.
- R6 O plano deve registrar os grupos antes do `build`.
- R7 A descoberta deve pesquisar os fatos do código antes de perguntar.
- R8 Cada rodada deve trazer todas as perguntas já respondíveis, numeradas e com recomendação. O dono decide; o silêncio não é resposta.
- R9 Uma pergunta que depende de outra deve esperar a rodada seguinte.
- R10 A descoberta termina quando não há decisão aberta. Adiamento explícito do dono conta como decisão. (premissa)
- R11 Cópia de trecho da skill `grill-me` deve levar crédito e o aviso da licença MIT. O kit não deve copiar trecho. (premissa)
- R12 `dh version` deve entrar como subcomando público no `usage()` e em `docs/contrato.md`, no mesmo PR (ADR-017).
- R13 `dh version` deve imprimir só o número da versão do binário, em uma linha. Ele não deve ganhar a flag `--version`. (premissa)
- R14 A entrega não deve criar trava nova no mod.
- R15 A linha "Documento até 2 rodadas" do `AGENTS.md` deve dizer o que o `/dh:auto` faz após a segunda validação.
- R16 A versão deve ser 2.3.0 (ADR-017).
- R17 Arquivo compartilhado, versão ou arquivo gerado não cria dependência entre grupos. O `/dh:auto` entrega as PRs em sequência e atualiza a branch após cada merge. Sem autorização de merge, abre todas a partir da `main`. (premissa)
- R18 Cada PR que muda o kit deve subir a versão; a tag segue a autorização (6). (premissa)
- R19 O `/dh:review` deve rodar por PR, antes do merge. (premissa)
- R20 No modo (a) do questionário, a descoberta adota a recomendação e a registra; nos modos (b) e (c), ela pergunta em rodadas. (premissa)
- R21 Esta entrega é uma PR só, sem merge, tag nem release. Os binários commitados fariam PRs paralelas conflitarem. (premissa do Coordenador)
- R22 Ficam fora de escopo as remoções de `plan-loop`, `dream`, `improve`, `decidir`, `release-manager` e da trava de formato.

## 4. Docs

- `.commands/auto.md`: segunda validação, parada por contradição de produto, grupos, PRs, review por PR e modos do questionário.
- `.commands/discover.md`: entrevista em rodadas e fim sem decisão aberta.
- `.skills/requirements-discovery/SKILL.md`: rodadas no lugar de uma pergunta por vez; fim sem decisão aberta.
- `.skills/document-review/SKILL.md`: exceção do `/dh:auto` após a segunda validação.
- `.skills/implementation-planning/SKILL.md`: o plano registra os grupos.
- `.agents/product-discovery.md`: entrevista em rodadas.
- `.agents/coordinator.md`: exceção do `/dh:auto` no limite de documento; perguntas em rodadas.
- `cmd/dh/perfis/pm.md`: entrevista em rodadas.
- `AGENTS.md`: regra "Documento até 2 rodadas" (R15).
- `docs/contrato.md`: `dh version` na seção 2 e na tabela de saídas.
- `README.md`: `dh version`, PRs por grupo e entrevista em rodadas.
- `docs/tutorial.html`: os mesmos três pontos do `README.md`.
- `CHANGELOG.md`: entrada 2.3.0.

`docs/adr/` não muda: o ADR-017 já cobre o subcomando novo. `docs/decisoes/` não muda: a entrega não grava decisões por `dh decidir`.

## Apêndice

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Não fazer nada | Mantém as 4 dores. |
| Terceira rodada de validação | Gasta mais e não atende "corrigir, registrar e seguir". |
| Uma PR por Task | Tasks dependentes não funcionam sozinhas. |

### Riscos

- Risco: a correção após a segunda validação fica sem conferência. · mitigação: registro (R3); QA e revisão de código continuam.
- Risco: PRs independentes conflitam em `CHANGELOG.md`, versão ou arquivo gerado. · mitigação: R17.
