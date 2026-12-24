# ADR-017 · Contrato congelado da 1.0

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-05 |
| Decisor | Daniel Malka (respostas às perguntas da auditoria da v1.0.0, cartão 374: "Pode seguir com as suas recomendações") |
| Origem | auditoria da v1.0.0 (cartão 374), etapas F2 e F3 |
| Reversibilidade | cara: depois da 1.0, desfazer um item congelado é quebra e só entra numa 2.0 |
| Relação | a lista exata fica em [`docs/contrato.md`](../contrato.md), conferida por `internal/kit/contrato_test.go`; a F2 (0.64.0) tirou `dh snapshot event` e `dh snapshot statusline` antes do congelamento; complementa o ADR-015, que classifica as regras do kit, mas não a superfície que o projeto consumidor usa |

## 1. Contexto

- Pergunta: o que um projeto que usa o kit pode tratar como estável a partir da 1.0, e como uma mudança nisso entra numa versão?
- Fato: até a 0.64.0 o esquema estava espalhado. As chaves do `project.yaml` vinham de seis arquivos de texto, o Go lia só duas delas, e nenhum arquivo dizia o que era público. Congelar sem um documento único congela algo que ninguém consegue conferir.
- Público da 1.0: o dono e o time dele. O repositório continua público, sem compromisso de suporte a terceiros.

## 2. Opções consideradas

| Dimensão | A · contrato escrito e testado | B · congelar tudo o que existe | C · sem contrato, só o CHANGELOG |
|---|---|---|---|
| O que congela | só o que o projeto consumidor usa | também agentes, skills e subcomandos de manutenção | nada declarado |
| Como provar uma quebra | teste contra `.commands/` e `usage()`, e a lista com fatos | não há lista para comparar | ler o diff |
| Custo de mudar o kit | baixo fora da lista | alto em toda mudança | nenhum, mas o time não sabe o que pode quebrar |

## 3. Decisão

- Escolhida: A.
- **Congela até a 2.0** (a lista exata está em `docs/contrato.md`):
  - os nomes dos comandos `/dh:*` marcados como estáveis e as formas de argumento citadas (`/dh:review pr <n>`, `/dh:review feature PRD-<n>`, `/dh:setup bootstrap`);
  - os subcomandos públicos do `dh` (`memory`, `facts check`, `snapshot prune`, `doctor`, `harness-path`, `link`, `projects`, `config`, `config set`, `config unset`), as flags do uso deles, os códigos de saída, os tokens (`absent`, `written <hash>`, `ok <n> fatos <m> candidatos`, `sha <curto>`, `sha ausente`, `removidos <n>`, a linha `status:` do `dh doctor`) e os campos do `--json`;
  - as chaves do `project.yaml`, do `local.yaml` e do `<home>/config.yaml`, com tipo e padrão;
  - o layout: a resolução de `<home>` (`DH_HOME`, `HOME`, `USERPROFILE`), `<home>/config.yaml`, `<home>/projects/<nome>/`, `<home>/sessions/`, `<repo>/.harness/` e os nomes de topo dentro do harness dir.
- **Escopo aceito**: as formas de argumento, os códigos de saída, a resolução de `<home>`, e o `REVIEW.md` e a `.worktrees/` na árvore do projeto entraram no contrato além da lista de decisões do Malka; o escopo foi aceito pelo Malka em 2026-12-05.
- **Fica livre**: agentes, skills, templates e o texto interno; as mensagens de erro; os ids e o conteúdo de `tasks/` e de `sessions/`; o corpo do relatório do `dh doctor`, menos a linha `status:`.
- **Experimental**: `/dh:plan-loop` (depende de CLIs de terceiros), `/dh:dream` (sem uso medido) e `/dh:improve` (só serve num checkout do kit); e o adapter `generic`. Só o adapter `claude-code` é estável.
- **Interno**: `dh validate` e `dh build` (manutenção do kit) e `dh snapshot subagents` (o Claude Code o chama, não a pessoa).
- Motivo decisivo: o time precisa saber o que pode quebrar uma automação ou um projeto, e o kit precisa continuar mudando agentes e skills sem pedir uma versão maior.
- Descartada B: congelaria subcomandos sem uso no projeto consumidor e todo o texto dos agentes, e qualquer melhoria viraria quebra.
- Descartada C: sem lista, ninguém prova se uma mudança quebrou algo.

## 4. Política de versão

- **Patch** (`x.y.Z`): correção que não muda nada da lista.
- **Minor** (`x.Y.0`): acréscimo compatível: um comando, subcomando, flag, campo de JSON, chave opcional ou valor novo; qualquer mudança em algo experimental ou interno, inclusive sair.
- **Major** (`X.0.0`): remover ou renomear um item congelado; mudar o tipo, o padrão ou o sentido de uma chave; mudar um token, um código de saída ou um campo do JSON; tornar obrigatório o que era opcional.
- **Marcar algo como experimental ou interno**: na mesma mudança, a linha do item em `docs/contrato.md` leva a marca (`experimental` ou `interno`), o uso do `dh` lista o subcomando depois de `internos:` quando for o caso, e o CHANGELOG diz isso. Um item novo pode nascer experimental ou interno. Rebaixar um item estável é quebra e só entra numa 2.0; promover um experimental a estável entra numa minor.
- O `docs/contrato.md` muda junto com o código, no mesmo PR. O teste `internal/kit/contrato_test.go` falha quando `.commands/` ou o `usage()` divergem da lista.

## 5. Consequências

- Fica mais fácil: saber o que pode mudar sem aviso; revisar um PR que toca a superfície; preparar a 1.0.0.
- Fica mais difícil: mudar um nome, uma flag ou uma chave congelada; isso agora espera uma 2.0.
- Dívida assumida: o `subagentStatusLine`, que alimenta o `dh snapshot subagents`, está marcado como obsoleto na CLI 2.1.337 em favor dos mods. Como o subcomando é interno, a saída dele não quebra o contrato. Registro em `docs/contrato.md` §6. (Cumprida: ver a emenda de 2026-12-15 ao fim.)
- Dívida assumida: o teste confere os nomes, as marcas e o texto de uso (inclusive o uso completo do `dh memory`), não as saídas, os tokens, os códigos de saída, os campos do JSON nem as chaves dos YAML. Essas partes dependem da revisão e dos testes de cada subcomando.

## 6. Validação

- Check que prova que funciona: `go test ./internal/kit/` (`contrato_test.go`): um arquivo novo, removido ou renomeado em `.commands/`, uma marca experimental além dos três, um subcomando novo, removido ou renomeado no `usage()`, ou uma mudança no texto de uso de um subcomando ou no uso completo do `dh memory` falham até a lista mudar.
- Sinal de que está falhando: um PR que muda a superfície sem tocar em `docs/contrato.md` passa no CI; ou uma versão menor remove um item estável.

## 7. Revisar quando

- O dono decidir publicar uma 2.0.
- Um comando experimental ganhar uso medido e merecer o estado estável.
- ~~O Claude Code deixar de chamar o `subagentStatusLine`.~~ Cumprido (emenda de 2026-12-15).

## Emenda de 2026-12-15

A dívida do `subagentStatusLine` (§5) se cumpriu e o gatilho de revisão (§7) disparou: o Claude Code removeu a chave na CLI 2.1.323 (a 2.1.346 avisa dela), a 1.10.1 a tirou do `settings.json` do plugin e o `dh snapshot subagents`, interno, fica por contrato e sem chamador. A "2.1.337" citada em §5 era a versão em que a chave foi vista como obsoleta; a remoção é a 2.1.323, como em `docs/contrato.md` §6. O restante do ADR segue como escrito.

## Emenda de 2026-12-23 (PRD-041)

Decisão do dono: a 2.0.0 marca a visão multi-CLI (`dh abrir`) e sai sem quebra de contrato. É uma exceção à regra de §4, que reservava a versão maior para quebras. Nada se descongela: tudo o que estava congelado continua congelado, o congelamento vale por toda a 2.x e uma quebra agora só entra numa 3.0. Onde este ADR diz "até a 2.0" ou "numa 2.0", leia 3.0.

## Emenda de 2026-12-24 (KIT-E5, v2.4.0)

Decisão do dono: saem os comandos experimentais `/dh:plan-loop`, `/dh:dream` e `/dh:improve` (§4: algo experimental sai numa versão menor). Sai também o subcomando experimental `dh decidir`. Não resta comando experimental; o subcomando de triagem segue experimental. As chaves `plan_loop.wave_cap` e `plan_loop.dispatch_cap`, lidas só pelo `/dh:plan-loop`, saem da lista congelada como resto dele: um `project.yaml` que as tenha continua válido e elas são ignoradas, sem 3.0. O nome `proposals/` continua no layout. O agente `release-manager` sai (agentes são livres, §3); `/dh:release` continua estável. Onde este ADR cita os três comandos como experimentais, inclusive o check do §6, vale esta emenda.
