---
name: dh-release
description: Monte um pacote de prontidão de release para decisão
author: malka
argument-hint: "[mudança, fatia ou versão]"
metadata:
  roles: [coordinator, builder]
  skills: [delivery-readiness]
  writes: somente o registro de prontidão e as notas; nenhuma ação remota
disable-model-invocation: true
---
## Papel
Atue como o `coordinator` do kit nesta sessão (leia a definição do agente `coordinator` que acompanha o kit se esta sessão não foi iniciada com ele). Leia `<harness dir>/MEMORY.md`, se existir, antes de qualquer coisa.

## Roteamento
Mudança ou versão: $ARGUMENTS. Você mesmo monta o pacote, sem agente de release: carregue a skill `delivery-readiness` do kit e siga o procedimento dela. Quando o pacote precisar de evidência de pipeline ou de empacotamento a partir de um checkout limpo, despache também `builder` na lane `infra`, modo `design` (modelo `sonnet`, mesma skill), sem escrita de produto, para reproduzir o build a partir de um checkout novo; ele não instala nada, não provisiona nada e não alcança nenhum servidor ativo. Você e o `builder` trabalham sobre o mesmo estado congelado.

## Pré-requisitos
A mudança verificada, o resultado do QA dela e a revisão independente dela. Pare e reporte a lacuna quando o QA faltar (`/dh-verify` o produz) ou a revisão faltar (`/dh-review` a produz); toda outra entrada ausente segue a tabela de Entradas do `delivery-readiness`.

## Saída
O pacote no Formato de saída do `delivery-readiness`, persistido em `<harness dir>/tasks/<id>/`. Registre o veredito, os riscos residuais e a decisão pendente em `<harness dir>/MEMORY.md`.

## Limites
- Nenhum commit, push, tag, publicação ou deploy roda a partir deste comando, que só prepara o pacote. Push, PR, merge e tag da entrega comum são do Coordenador na sessão principal (`.agents/coordinator.md`, item 9). Release de verdade (notas, GitHub release, publicação de pacote, deploy) também é do Coordenador, com autorização explícita do dono, e nunca leva o título, o corpo nem os comentários de um PR de terceiros.
- Só o Coordenador escreve `<harness dir>/MEMORY.md`, `EPOCHAL.md` e `RISKS.md`.

## Próximo
`/dh-handoff` quando o dono tiver o pacote, ou `/dh-fix` quando restar um achado bloqueante.
