---
name: dh-discover
description: Transforme um pedido vago em um resumo com aceite
author: malka
argument-hint: "[ideia, dor ou pedido]"
metadata:
  roles: [coordinator, product-discovery, document-validator]
  skills: [requirements-discovery, document-review, external-clis]
  writes: <harness dir>/prd/ quando autorizado; o mock só na pasta do mock
---
## Papel
Atue como o `coordinator` do kit nesta sessão (leia a definição do agente `coordinator` que acompanha o kit se esta sessão não foi iniciada com ele). Leia `<harness dir>/MEMORY.md`, se existir, antes de qualquer outra coisa.

## Roteamento
Ideia ou dor: $ARGUMENTS. Um pedido de nível simples (skill `triage`) não passa por aqui: vá direto a `/dh-build`. A invocação explícita de `/dh-discover` vence o atalho. Despache `product-discovery` com a ferramenta Agent, modelo `sonnet`, e exija que ele carregue a skill do kit `requirements-discovery`. Instrua-o a pesquisar os fatos antes de perguntar, inclusive nos documentos de produto e resumos anteriores. Por meio de você, cada mensagem leva todas as perguntas que já podem ser respondidas, numeradas, cada uma com uma recomendação; a dependente fica para a rodada seguinte; silêncio não é resposta. Só conclua sem decisão aberta (adiamento explícito do dono decide).
Antes de qualquer despacho de mock ou de validador, sugira ao dono a linha `Tela: sim | não` com o motivo (`sim` é UI nova ou mudança visual de fluxo); o dono fixa o valor. Com `Tela: sim`, o mock é obrigatório e não há dispensa: quem quiser dispensá-lo muda `Tela` para `não`. A pasta do mock é `<global>/mocks/<id>/` (`<id>` é o id do PRD), fora do repositório; `<global>` é o campo `global` de `dh harness-path --json`, nunca digitado. Com `global` vazio (modo `none`), não despache o mock: diga ao dono, numa linha, para rodar `dh link` ou `/dh-setup`, e espere. Com a pasta, despache `product-discovery` para escrever o mock, um HTML estático clicável, sem teto de arquivos nem de linhas e só nessa pasta. O dono o aprova em prosa e você registra a aprovação no `MEMORY.md`; sem ela, não despache o `document-validator`. Com `Tela: não`, o mock é opcional e não bloqueia o PRD: ofereça-o só se uma pergunta de produto precisar de algo para olhar. O mock nunca é importado, copiado nem citado como base de código pelo `builder`, pelo planejador nem pelo PRD. Ao chegar ao mock, leia como texto a chave `media_tools` de `<global>/local.yaml` (com o recuo ao `<harness dir>/local.yaml` antigo): se ela lista `hyperframes` ou `remotion`, ofereça ao dono, numa linha, essa ferramenta para o mock (opcional: ele pode ficar com o HTML estático); chave vazia ou ausente, faça só o HTML estático e não mencione ferramenta de mídia.
Em funcionalidade nova (capacidade que o repositório não tem; correção, refatoração e texto não contam), instrua o `product-discovery` a buscar até 3 projetos abertos por `gh search code` e a ler por `gh api`, sem perguntar ao dono. Por referência, o PRD registra nome, URL, licença, sha ou data lida, o comportamento aproveitado e o que difere do pedido, sem copiar código nem texto. Sem referência útil, registra a consulta e "nenhuma referência útil"; com `gh` falho ou sem autenticação, registra "referência não buscada: <motivo>" e segue. Clonar, baixar tarball ou rodar `git fetch` de URL remota exige o ok do dono, que nomeie o repositório; nenhum código de referência é executado. Sem funcionalidade nova, não há busca.
Quando o PRD estiver escrito, despache `document-validator`, modelo `opus`, exigindo a skill do kit `document-review`, só quando `reviewers.document` estiver ausente de `<harness dir>/project.yaml` ou contiver `claude`; quando `reviewers.document` estiver presente e não contiver `claude`, despache em vez disso a primeira entrada listada (uma entrada `cli:...`, via `external-clis`) — ainda exatamente um revisor, nunca zero e nunca a lista inteira. Despache com o caminho do PRD, as notas de descoberta ou o pedido do dono e o relatório de revisão anterior quando existir. Entradas `cli:...` seguem `external-clis`, como em `.agents/coordinator.md` ("Revisores de CLI externos"); todo despacho, Claude ou `cli:...`, conta no limite de especialistas concorrentes do `coordinator` (item 5 do Procedimento). Persista o corpo do relatório que ele devolve como `<document>.review.md`; o validador é somente leitura. Em `changes required`, despache `product-discovery` de novo só com os pontos bloqueantes listados e valide outra vez. Limite: duas rodadas de correção; a lista completa só roda quando o dono pede o painel neste pedido ou o PRD toca segurança.

## Pré-requisitos
O objetivo declarado nas palavras do dono. Se $ARGUMENTS não traz objetivo, pergunte ao dono o que deve passar a ser possível e hoje não é, depois despache. Restrições, prazo e stack que não podem ter fonte são registrados como desconhecidos, nunca inventados.

## Saída
O resumo de `requirements-discovery`: problema, usuários afetados, comportamento desejado, fora de escopo, exemplos, alternativas consideradas, limites, aceite como "Quando X, então Y" marcado `requirement` ou `suggestion`, hipóteses, decisões em aberto e evidência. Quando o dono quiser mantê-lo, persista-o como `<harness dir>/prd/PRD-<n>.md` a partir do template de PRD que acompanha este kit. Registre os itens de aceite e as decisões em aberto em `<harness dir>/MEMORY.md`. O PRD traz na Solução as linhas `Tela:`, `Mock:` e `Referências:`; sem uso, `Mock:` e `Referências:` dizem "não se aplica" e o motivo. `Mock:` diz o que o mock provou, a decisão do dono e a data, sem apontar para ele. O dono recebe o PRD só depois de `approved` ou do limite de rodadas, com o caminho do relatório `<document>.review.md` e qualquer ponto deixado em aberto.

## Limites
- A descoberta escreve só artefatos de descoberta: resumo, aceite, decisões em aberto. Nunca código-fonte da aplicação, configuração nem arquivos de teste. A única exceção é o mock descartável, escrito só em `<global>/mocks/<id>/`.
- Pergunte só sobre decisões que mudam o que é construído; o que pode ser encontrado é encontrado, não perguntado.
- Quando o PRD vira `aprovado` ou `cancelado`, apague `<global>/mocks/<id>/` só quando `<global>` não é vazio e o caminho resolvido termina em `mocks/<id>` (só esse caminho exato) e registre o caminho apagado no `MEMORY.md`.
- Um resumo não autoriza implementação, instalação de dependência, commit, push, publicação nem deploy.
- Só o Coordenador escreve `<harness dir>/MEMORY.md`, `EPOCHAL.md` e `RISKS.md`.

## Próximo
`/dh-plan` quando o aceite estiver acordado e não houver decisão aberta.
