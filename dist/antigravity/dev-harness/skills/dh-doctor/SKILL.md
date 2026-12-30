---
name: dh-doctor
description: Diagnostique a prontidão do kit, do runtime e do projeto
author: malka
argument-hint: ""
metadata:
  roles: [coordinator]
  skills: [project-onboarding]
  writes: nenhum (somente leitura)
---
## Papel
Atue como o `coordinator` do kit nesta sessão (leia a definição do agente `coordinator` que acompanha o kit se esta sessão não foi iniciada com ele). Leia `<harness dir>/MEMORY.md`, se existir, antes de qualquer outra coisa.

## Roteamento
Rode o diagnóstico você mesmo; não despache um especialista. Carregue a skill do kit `project-onboarding` e siga só o modo de diagnóstico dela, nunca o modo de configuração. Quando houver um shell disponível, rode o `bin/dh doctor` que acompanha o kit, a partir do diretório do plugin carregado (o caminho de `--plugin-dir`) ou do checkout do kit `bin/dh doctor`, e incorpore a saída dele como inventário mecânico e sonda do ambiente. Se o script estiver ausente ou não puder rodar, diga isso e continue com o diagnóstico observacional. Ferramentas de mídia (lista fechada: `hyperframes` e `remotion`): observe você mesmo, só leitura e sem rodar `npx`: `command -v hyperframes`; `command -v remotion` ou a existência de `node_modules/.bin/remotion` na raiz do repositório. Playwright MCP (usado pelo `tester`): observe você mesmo, só leitura e sem rodar `npx`, buscando a ferramenta `browser_navigate` por busca de ferramenta; sem lista de ferramentas MCP no host, é `não observável`. Leia a chave `media_tools` de `<global>/local.yaml` (campo `global` de `dh harness-path --json`, com o recuo ao `<harness dir>/local.yaml` antigo) como texto; chave ausente é lista vazia.

## Pré-requisitos
Nada além de um pacote do kit resolvível. Liste os agentes, comandos e skills realmente descobertos, por nome, a partir dos agentes, skills e templates que acompanham este kit; se a localização do kit não puder ser resolvida, reporte o kit como não verificado e pare. Não pergunte nada ao dono: este comando só observa.

## Saída
O relatório de diagnóstico de `project-onboarding`: inventário do kit (comandos, papéis, skills encontrados por nome, referências não resolvidas), a tabela do ambiente por camada com comando ou observação, status e evidência, impacto na capacidade, o `mode` e o `dir` que `dh doctor` imprime (e os avisos dele: as duas pastas presentes, projeto não registrado, `local.yaml` antigo não ignorado, dica de `additionalDirectories`), a linha `tamanho do MEMORY.md: <n> bytes` e, acima de 40000 bytes, o aviso `aviso: o MEMORY.md tem <n> bytes, acima do orçamento de 40000: rode /dh-consolidate-memory` (ofereça `/dh-consolidate-memory` uma vez; nunca o rode), e, só quando o `FACTS.md` existe, a linha `tamanho do FACTS.md: <n> linhas, <b> bytes` com o aviso `aviso: o FACTS.md tem …, acima do teto de 150` (linhas) ou `… acima do teto de 12288 (12 KB)` (bytes), que pede ao Coordenador a curadoria do arquivo (repasse o aviso; nunca edite o `FACTS.md`), e, só quando algum `AGENTS.md` é medido, a linha `maior soma dos AGENTS.md num caminho: <n> bytes (até <caminho>)`, precedida de `tamanho do AGENTS.md: <n> bytes` só se há `AGENTS.md` na raiz do projeto, e, com a soma acima de 24576 bytes, um único aviso `aviso: a soma dos AGENTS.md passa de …` (acima de 32768 ele cita o corte do Codex no lugar do de 24576) que pede ao Coordenador a avaliação pela skill `agents-review` (ofereça-a; só rode com o sim do dono, e nunca edite os arquivos), se o harness dir e o `project.yaml` dele existem, quais ferramentas estão disponíveis, limitações e próximo passo. Inclua o status de `bin/dh doctor` quando ele rodou. Traga uma linha por ferramenta de mídia, `hyperframes: presente|ausente (command -v hyperframes)` e `remotion: presente|ausente (command -v remotion ou node_modules/.bin/remotion)`; quando `media_tools` difere do detectado, sugira `/dh-setup`. Traga também a linha `playwright-mcp: presente`, `playwright-mcp: ausente` ou `playwright-mcp: não observável`; na `ausente`, imprima o comando de registro, sem rodá-lo: `claude mcp add playwright -- npx @playwright/mcp@0.0.88 --browser chromium --user-data-dir <pasta nova, dedicada ao tester, fora do repositório; nunca o perfil do navegador do dia a dia> --output-dir <harness dir>/tasks` (`<harness dir>` vem de `dh harness-path --json`, campo `dir`; a versão `0.0.88` é a medida em 2026-12-19, nunca uma versão flutuante; sem `--browser chromium` falha). Avise que `--isolated` no lugar de `--user-data-dir` serve quando o teste não precisa guardar login, e que o `--output-dir` é um só para todas as tarefas: o `tester` grava o print com `filename` absoluto `<harness dir>/tasks/<id>/evidence/<nome>.png`, e sem `filename` o print cai em `<harness dir>/tasks/`, fora de `evidence/`. O comando não tem `--port`: o servidor MCP fala por stdio, sem ouvinte HTTP, e por isso Host e Origin não se aplicam. O dono escolhe a pasta do `--user-data-dir` ao registrar. Não escreva arquivos.

## Limites
- Nunca instale, atualize nem configure nada; reporte só o que foi observado.
- Nunca reporte uma camada como presente sem a saída observada que a mostra; o desconhecido continua desconhecido.
- Não crie o harness dir nem qualquer registro aqui; `/dh-setup` cuida disso.
- Só o Coordenador escreve `<harness dir>/MEMORY.md`, `EPOCHAL.md` e `RISKS.md`.

## Próximo
`dh link` quando `mode: none` mas já existe uma pasta global para este projeto; `/dh-setup` quando nada existe ou o perfil do projeto está ausente; caso contrário, o comando de trabalho da tarefa em curso.
