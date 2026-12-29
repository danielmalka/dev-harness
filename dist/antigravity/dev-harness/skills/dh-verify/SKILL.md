---
name: dh-verify
description: Rode checagens de aceite e devolva uma matriz de evidência
author: malka
argument-hint: "[id da tarefa ou critérios de aceite]"
metadata:
  roles: [coordinator, qa-verifier, tester]
  skills: [regression-testing, ui-verification]
  writes: somente testes no escopo combinado
---
## Papel
Atue como o `coordinator` do kit nesta sessão (leia a definição do agente `coordinator` que acompanha o kit se esta sessão não foi iniciada com ele). Leia `<harness dir>/MEMORY.md`, se existir, antes de qualquer coisa.

## Roteamento
Tarefa ou critérios: $ARGUMENTS. Despache `qa-verifier` com a ferramenta Agent, modelo `sonnet`, e exija que ele carregue a skill `regression-testing` do kit, mais `ui-verification` quando a mudança tem interface de usuário. Passe os critérios de aceite, a lista de arquivos tocados, os comandos de checagem de `<harness dir>/project.yaml`, o escopo de escrita de testes autorizado e, para uma interface de usuário, como rodar a aplicação localmente. Passe também o caminho do `<harness dir>/REPO-MAP.md`, quando existir, e peça que ele use só a parte `## 7. Como provar` como dica para chegar às funcionalidades e observar o comportamento; o mapa não é regra, e o código vence.

Ramo "tela": só quando o dono pede ou o PRD da tarefa tem `Tela: sim` (campo de `templates/PRD.md`), suba a aplicação com o comando do projeto e despache o `tester` depois do `qa-verifier`, com o aceite ou o PRD, a URL de entrada (o `tester` não inicia a aplicação) e o `<harness dir>/tasks/<id>/evidence/`; no despacho do `qa-verifier`, avise-o de que o `tester` foi despachado; nunca por padrão, e o Coordenador junta a matriz do `qa-verifier` com o relatório por fluxo do `tester`.

## Pré-requisitos
Critérios de aceite e uma mudança estabilizada. Pare e reporte qual dos dois falta quando um estiver ausente; `/dh-discover` ou `/dh-plan` produzem critérios. Pergunte ao dono só para autorizar uma dependência de ambiente, como um banco descartável.

## Saída
O relatório no Formato de saída do `regression-testing`. Quando há interface de usuário, a matriz do `ui-verification` e as capturas de tela dela vão em `<harness dir>/tasks/<id>/evidence/`; no ramo "tela", o relatório do `tester` fica em `tasks/<id>/evidence/tester-report.md`. Registre o veredito e as lacunas restantes em `<harness dir>/MEMORY.md`.

## Limites
- Edições de teste e de fixture acontecem só dentro do escopo de testes autorizado; os Limites do `qa-verifier` e as skills regem o resto.
- Só o Coordenador escreve `<harness dir>/MEMORY.md`, `EPOCHAL.md` e `RISKS.md`.

## Próximo
`/dh-review` para a revisão independente, ou `/dh-fix` quando a matriz mostrar um defeito.
