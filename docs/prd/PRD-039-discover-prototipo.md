# PRD-039 · Discover com mock e repositório de referência

| Campo | Valor |
|---|---|
| Status | entregue em 1.21.0 |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-16 / 2026-12-18 |
| Tickets | a definir pelo planejador: uma tarefa por fatia (A, B); a B depende da A |
| Origem | cartão 484 do Organizar (aprovado em 2026-12-15; decisões de 2026-12-16 nas notas do cartão); decisão do dono em 2026-12-16 sobre o repositório de referência ("3) Vamos na a") |
| Depende de | PRD-040 "dados sempre globais" (entregue nas versões 1.17.0 a 1.19.0; o campo `global` de `dh harness-path --json` existe e define a pasta global do projeto). `AGENTS.md` (regra de clone, decisão de 2026-11-04; portabilidade, decisão de 2026-12-13). Ligação opcional: cartão 490 (`dh decidir`, PRD-038), sem dependência |

## 1. Problema

O `/dh:discover` hoje só conversa e escreve. Fatos lidos em 2026-12-16:

- `.commands/discover.md` e `.skills/requirements-discovery/SKILL.md` não têm passo de mock nem de repositório de referência.
- A skill (passo 9) manda encaminhar a um "protótipo" a pergunta que precisa de algo para olhar, mas não diz quando, onde ele mora, quem o faz nem como acaba.
- O limite do agente `product-discovery` proíbe código da aplicação. Nada diz se um arquivo descartável fora do produto é permitido.

Impacto (hipótese, vinda do cartão 484 e da análise do podcast citada nele): o dono aprova um PRD de tela sem ver a tela, e o erro aparece só depois do `builder`. O discover também não olha se um projeto aberto já resolve o problema, e reinventa o desenho.

Não há medição própria do kit sobre esse custo. O PRD não afirma número.

## 2. Solução

Dois passos novos no discover. Cada um deixa uma linha de evidência no PRD. A entrega tem duas fatias.

- **Fatia A (núcleo, portátil):** mock em HTML estático clicável, repositório de referência e a linha `Tela`.
- **Fatia B:** `/dh:setup` e `/dh:doctor` detectam ferramentas de mídia (ex.: hyperframes, remotion) e o Coordenador grava o resultado no perfil local (`local.yaml` da pasta global). O discover só as oferece ao dono quando presentes. O mock da fatia A não depende delas.

- **Mock.** Artefato descartável feito só para tirar dúvida de produto. Em tarefa com tela (UI nova ou mudança visual de fluxo) o mock é obrigatório. Nas demais, o mock é opcional. Ele mora na pasta global do projeto, fora do repositório em qualquer modo do harness que tenha pasta global (no modo `none` não há; ver R5). O dono o aprova antes do PRD ir ao validador, e o Coordenador o apaga no fim do discover. A versão de verdade se refaz do zero no `builder`.
- **Repositório de referência.** Em funcionalidade nova, o discover procura projetos abertos que já fazem algo parecido, lê o que importa e registra no PRD o que aproveitou como comportamento. A busca usa `gh search code` e a leitura usa `gh api`, sem pergunta. Clonar só com o ok do dono, nomeando o repositório.

Termos deste PRD:

- **mock**: o artefato descartável acima. Para tela, é um arquivo HTML estático clicável.
- **tela**: UI nova ou mudança visual de fluxo.
- **linha `Tela`**: campo `Tela: sim | não` do PRD. O Coordenador sugere o valor, o dono o fixa no discover. `sim` torna o mock obrigatório.
- **pasta do mock**: `<global>/mocks/<id>/`, onde `<global>` vem do campo `global` do `dh harness-path --json` (PRD-040).
- **funcionalidade nova**: capacidade que o repositório não tem hoje. Correção, refatoração e mudança de texto não contam.

### Aceite (lista fechada)

1. Quando a linha `Tela` do PRD é `sim`, então o discover produz o mock, o dono o aprova, e só depois o PRD vai ao `document-validator`. [requirement]
2. Quando a linha `Tela` é `não`, então o mock é opcional e o discover só o oferece se uma pergunta de produto precisar de algo para olhar. [requirement]
3. Quando o mock existe, então ele está na pasta do mock, e nenhum `git status` do repositório o mostra, nos modos `repo` e `global`. [requirement]
3b. Quando a linha `Tela` é `sim` e o campo `global` do `dh harness-path --json` vem vazio (modo `none`), então o Coordenador não despacha o mock, diz ao dono em uma linha para rodar `dh link` ou `/dh:setup` e espera; o dono que não quiser registrar muda `Tela` para `não`. [requirement]
4. Quando o discover termina (PRD aprovado ou cancelado), então o Coordenador apaga o mock e o PRD diz o que ele provou. [requirement]
5. Quando o pedido é funcionalidade nova, então o discover busca referências por `gh search code` e `gh api` sem perguntar ao dono. [requirement]
6. Quando o discover quer clonar um repositório de referência, então o Coordenador pergunta ao dono nomeando o repositório. [requirement]
7. Quando o PRD sai do discover, então ele traz as linhas `Tela`, `Mock:` e `Referências:`, mesmo que `Mock:` e `Referências:` digam "não se aplica" com motivo. [requirement]
8. Quando `/dh:setup` roda e uma ferramenta de mídia da lista fechada (hyperframes, remotion) está presente, então o Coordenador grava só a chave `media_tools` do `local.yaml` da pasta global, e o discover a oferece ao dono ao fazer o mock; o `/dh:doctor` só relata a presença, sem gravar. [requirement] (fatia B)
9. Quando `media_tools` está vazia ou ausente no `local.yaml`, então o discover faz só o HTML estático e não a menciona. [requirement] (fatia B)

## 3. Regras

- R1 O texto novo deve ficar em pt-BR (ADR-011). Identificadores e comandos ficam em inglês.
- R2 O template do PRD deve ganhar a linha `Tela: sim | não`. O Coordenador sugere o valor com o motivo, o dono o fixa no discover, e o discover não deve despachar o mock nem o validador antes disso.
- R3 Quando `Tela` é `sim`, o `.commands/discover.md` e a skill `requirements-discovery` devem exigir o mock antes do despacho do `document-validator`. O Coordenador não deve despachar o validador sem a aprovação do dono registrada no `MEMORY.md`. Não há dispensa do mock com `Tela: sim`; o dono que quiser dispensá-lo muda `Tela` para `não`.
- R4 Quando `Tela` é `não`, o mock é opcional e não bloqueia o PRD.
- R5 O mock deve morar na pasta do mock, na pasta global do projeto, nos modos `repo` e `global`, nunca na árvore do produto. No modo `none` o campo `global` vem `""` e não há pasta: com `Tela: sim`, o Coordenador não despacha o mock, diz ao dono em uma linha para rodar `dh link` ou `/dh:setup` e espera; o dono que não quiser registrar muda `Tela` para `não` (mesma regra da R3). O caminho é `<global>/mocks/<id>/`, com `<global>` vindo do campo `global` do `dh harness-path --json` (PRD-040). O texto do kit deve pedir o campo ao `dh`, nunca digitá-lo.
- R6 O Coordenador deve apagar a pasta do mock quando o PRD vira `aprovado` ou `cancelado`, e deve registrar no `MEMORY.md` o caminho apagado. O PRD não deve apontar para o mock apagado.
- R7 O mock não deve ser importado, copiado nem citado como base de código pelo `builder`, pelo planejador ou pelo PRD. O PRD cita só o que o mock provou, em comportamento.
- R8 O PRD deve trazer, na seção Solução, as linhas `Tela:`, `Mock:` e `Referências:`. A linha `Mock:` diz o que o mock provou, a decisão do dono sobre ele e a data. A linha `Referências:` segue a R12. Sem uso, `Mock:` e `Referências:` dizem "não se aplica" e o motivo. O `templates/PRD.md` deve ganhar as três linhas.
- R9 O agente `product-discovery` deve poder escrever na pasta do mock sem limite de arquivos nem de linhas. Fora dessa pasta, a proibição de escrever código do produto continua valendo, e o agente não deve escrever nada fora dos artefatos de descoberta. Hoje esse limite é só prosa, sem hook que o imponha, e está em três lugares (`.agents/product-discovery.md`, Missão e Limites; `.commands/discover.md`, Limites; `.skills/requirements-discovery/SKILL.md`, linha 14); as três frases mudam juntas.
- R10 O discover deve buscar referências em funcionalidade nova por `gh search code` e ler arquivos por `gh api`, sem pergunta ao dono. Quando `gh` falha ou não está autenticado, o discover registra "referência não buscada: <motivo>" e segue.
- R11 O discover não deve clonar, baixar tarball nem rodar `git fetch` de URL remota sem o ok do dono que nomeie o repositório (`AGENTS.md`, decisão de 2026-11-04). O discover não deve rodar código de repositório de referência.
- R12 O discover deve registrar no PRD, por referência, estes campos: nome, URL, licença, sha ou data lida, o comportamento aproveitado e o que difere do pedido. O limite é de até 3 referências. O PRD não deve copiar código nem texto de referência; ele cita comportamento.
- R13 Quando a busca não acha referência útil, o PRD deve registrar a consulta feita e "nenhuma referência útil".
- R14 O texto novo não deve exigir recurso que só existe no Claude Code (`AGENTS.md`, portabilidade). O mock é um arquivo comum e a busca usa `gh`.
- R15 O texto novo não deve depender do `dh decidir` (cartão 490). Quando o `dh decidir` existir, o dono pode aprovar o mock por ele; sem ele, a aprovação é em prosa.
- R16 Em tarefa com `Tela: não` e sem funcionalidade nova, o discover não deve exigir mock nem executar busca de referências. O discover pode oferecer o mock só se uma pergunta de produto precisar de algo para olhar (R4), e o PRD ainda registra `Mock:` e `Referências:` como "não se aplica" com motivo (R8).
- R17 A tarefa de cada fatia deve levar as docs no mesmo PR (premissa de limpeza e regra de docs). `dist/` só muda por `go run ./cmd/dh build`. Cada fatia fecha com `go test ./...`, `go run ./cmd/dh validate .` e build sem diferença em `dist/`. A fatia B, se tocar `cmd/` ou `internal/`, leva a prova de clone limpo.
- R18 O `.commands/discover.md` deve manter a linha 3 (`description`), porque o `docs/contrato.md` cita `.commands/discover.md:3` como fato. O contrato da 1.0 não muda na fatia A. Na fatia B, se a saída do `dh doctor` ou do `setup` mudar, `docs/contrato.md` muda no mesmo PR.
- R19 O PRD-040 deve estar entregue antes da fatia A. Sem ele, a R5 não tem como resolver o caminho.
- R20 (fatia B) O `/dh:setup` e o `/dh:doctor` devem tratar as ferramentas de mídia da lista fechada (hyperframes, remotion). Detecção, sem instalar nem rodar `npx`: hyperframes por `command -v hyperframes`; remotion por `command -v remotion` ou pelo arquivo `node_modules/.bin/remotion` na raiz do repositório. Quem grava é o Coordenador, no `/dh:setup`: só a chave `media_tools` do `local.yaml` da pasta global (as outras chaves ficam intactas; sem ferramenta detectada e sem arquivo, não cria o arquivo). Formato: linha de topo `media_tools:` seguida de itens `- hyperframes` e `- remotion`; chave ausente = nenhuma; lido como texto, sem analisador, e o `dh` não o lê. O `/dh:doctor` continua somente leitura (`writes: nenhum`): relata uma linha por ferramenta (`presente` ou `ausente`) e sugere `/dh:setup` quando `media_tools` difere do detectado. Nenhum dos dois instala nada.
- R21 (fatia B) O discover só deve oferecer uma ferramenta de mídia ao dono quando `media_tools` do `local.yaml` (pasta global, com o recuo já descrito para o arquivo antigo) a lista. A oferta é opcional, e o dono pode ficar com o HTML estático.

## 4. Docs

- `.commands/discover.md`: passos de mock e de referência, linha `Tela` e limite de escrita (R2, R3, R5, R6, R9, R10, R11).
- `.skills/requirements-discovery/SKILL.md`: passo 9 (protótipo vira mock), novo passo de referência, linhas `Mock:` e `Referências:` no formato de saída (R2, R8, R12, R13).
- `.agents/product-discovery.md`: escrita sem teto só na pasta do mock (R9).
- `.commands/setup.md` (detecta e grava `media_tools`), `.commands/doctor.md` (só relata) e `docs/contrato.md` §3 (chave nova do `local.yaml`) mais `.skills/external-clis/references/local.yaml.example` (fatia B; R18, R20, R21). `internal/doctor/` não muda: o relato sai do Coordenador, sem Go novo.
- `templates/PRD.md`: as três linhas novas na Solução (R2, R8).
- `docs/tutorial.html`: item do `/dh:discover` (`:702`); a tabela de comandos (`:804`) só se a linha do `discover` mudar.
- `docs/glossario.md`: o termo "mock" (e "tela") entra em §2, pois não há hoje; sem par em `rotulos_test.go`, por não ser rótulo lido por outro arquivo (a menos que o dono queira `Tela:` em §7).
- `CHANGELOG.md`: versão menor, com a mudança de comportamento do discover.
- `internal/kit` (testes de prosa): nenhum teste prende hoje `discover.md` ou `product-discovery.md` por inteiro; só `decidir_prose_test.go` prende trechos do discover e da skill (oferta do formulário), e `facts_reading_contract_test.go` proíbe a leitura de fatos no `product-discovery.md`. Entra um teste de prosa novo para as regras deste PRD.

## Apêndice

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Mock opcional sempre (texto original do cartão 484) | O dono decidiu em 2026-12-16: obrigatório com tela. |
| Mock obrigatório em toda tarefa | Custo sem ganho em tarefa sem tela; o dono manteve opcional. |
| Subcomando `dh` para criar e apagar o mock | Mudança de código e de contrato 1.0 para uma tarefa de texto; o `rm` do Coordenador basta. |
| Clonar sempre a referência | Contraria a regra de clone do `AGENTS.md`; o dono escolheu `gh search code` e `gh api`. |
| Dois PRDs (mock e referência) | Mesma mudança em `discover.md` e na skill; ficam na fatia A. |
| Mock na pasta do harness dir do modo `repo` | Pode aparecer no `git status` (achado da validação); o dono fixou a pasta global (PRD-040). |
| Dispensa do mock com `Tela: sim` | Contradiz a decisão de 2026-12-16; quem dispensa muda `Tela` para `não`. |
| Tirar o limite de escrita do `product-discovery` por inteiro | O dono aceitou liberar só dentro da pasta do mock. |

### Riscos e decisões pendentes

- Risco: o `product-discovery` escrever HTML abre a porta para código de produto no mock · mitigação: R5, R7 e R9 limitam pasta, uso e escrita; o limite de escrita é só prosa (sem hook), então a mitigação é texto mais teste de prosa.
- Risco: critério de `Tela` subjetivo · mitigação: o Coordenador sugere com motivo e o dono fixa (R2).
- Risco: o PRD-040 atrasar ou mudar o desenho do caminho · mitigação: R19 e R5 não fixam o mecanismo.
- Hipótese: o ganho do mock e da referência vem do cartão 484 e não foi medido; seria desmentida por mocks que o dono aprova e depois mudam no `builder` na maioria das tarefas.
- Verificado no planejamento (2026-12-18): testes de prosa (ver §4), método de detecção e formato de `media_tools` (R20).
- Nenhuma decisão pendente do dono.

### Decidido pelo dono em 2026-12-16

1. **Onde o mock mora:** na pasta global do projeto, em qualquer modo do harness; `<global>/mocks/<id>/`, com `<global>` do campo `global` de `dh harness-path --json` (PRD-040). Apagado ao aprovar ou cancelar o PRD.
2. **Tem tela:** linha `Tela: sim | não` no PRD, discutida no discover; o Coordenador sugere, o dono fixa; `sim` torna o mock obrigatório.
3. **Mock:** fatia A, HTML estático clicável aprovado pelo dono; fatia B, `/dh:setup` e `/dh:doctor` detectam ferramentas de mídia e o discover as oferece só quando presentes.
4. **Referências:** até 3, com campos fixos (R12).
5. **Quem escreve o mock:** o `product-discovery`, sem teto de arquivos ou linhas só dentro da pasta do mock; a proibição de código do produto continua.
6. **Ordem:** PRD-040 antes do PRD-039.

### Premissas assumidas

- A fatia A é texto do kit e não muda o contrato da 1.0. A fatia B toca `setup` e `doctor`.
- O cartão 490 é só ligação opcional.
- Modo `none`: sem pasta global, `Tela: sim` para e orienta `dh link` ou `/dh:setup` (R5). O padrão não perde dado nem escopo; mock sem registro exigiria outra origem de pasta (ADR-007), decisão de arquitetura.
- Gravação das ferramentas de mídia: o Coordenador no `/dh:setup`; o `dh` não lê nem escreve `local.yaml` e o doctor é somente leitura. Se o dono quiser o doctor gravando, o `writes:` dele deixa de ser "nenhum" e o contrato do comando muda.
- Detecção só por PATH e `node_modules/.bin`: `npx remotion` baixaria código (instalação, vedada). Detectar por `package.json` seria uma linha a mais no setup.
- Sem Go na fatia B: o relato do doctor vem do Coordenador (`command -v`), não de `internal/doctor`. Linhas na saída do `dh doctor` exigiriam `probe` e teste, e mudariam a prova de clone limpo.
- `<id>` da pasta do mock é o id do PRD (`PRD-039`), por não haver outro id estável no discover.
- `/dh:auto` encadeia o discover, e a parada para aprovar o mock vale também ali, como as demais decisões do dono; a fatia A confere `.commands/auto.md` e devolve ao Coordenador qualquer contorno.
- "Funcionalidade nova" exclui correção, refatoração e texto.

## Resumo executado

- **Entregue**: o discover ganhou a linha `Tela`, o mock descartável na pasta global, as referências por busca no GitHub e, na fatia B, a detecção das ferramentas de mídia no setup e no doctor com a oferta no mock, como a Solução descreve (A 1.20.0, PR #137, d2419d2; B 1.21.0). Tudo é texto do kit e testes de prosa; nenhuma regra ficou sem honrar. Revisão de código da B: ver o relatório da PR.
- **Regras**:
  - R1, R14, R15: honradas. Texto em pt-BR; o teste de prosa prende a ausência de `AskUserQuestion`, `run_in_background` e `Monitor` e a linha 3 do `discover.md` como `description:` (`internal/kit/discover_mock_prose_test.go`, `TestDiscoverTextIsPortableAndKeepsDescriptionOnLine3`). O texto não depende do `dh decidir`.
  - R2, R3, R4, R16: honradas. Linha `Tela: sim | não`, o dono fixa antes de qualquer despacho, mock obrigatório sem dispensa com `sim` e validador só após a aprovação registrada no `MEMORY.md`; com `não` o mock é opcional (`.commands/discover.md`, skill `requirements-discovery` passo 10; `TestDiscoverTelaGatesTheValidatorWithoutWaiver`). O `/dh:auto` sempre para na aprovação do mock com `Tela: sim` e, por extensão do Coordenador, para o dono fixar `Tela` (`.commands/auto.md:16`; `TestAutoAlwaysStopsForMockApproval`, `TestAutoStopsForOwnerToFixTela`). Decisão do dono em 2026-12-18 (opção 1), só do registro.
  - R5: honrada. `<global>/mocks/<id>/` com `<global>` do campo `global` de `dh harness-path --json`, sem caminho digitado; no modo `none` o Coordenador não despacha o mock, pede `dh link` ou `/dh:setup` e espera (`TestDiscoverMockLivesInGlobalFolderAndNoneModeStops`).
  - R6, R7: honradas. Apaga ao `aprovado` ou `cancelado` só com `<global>` não vazio e caminho resolvido terminando em `mocks/<id>`, e registra o caminho no `MEMORY.md` (`.commands/discover.md:29`; `TestDiscoverMockDeletionIsGuardedAndLogged`); o mock não vira base de código.
  - R8: honrada. `templates/PRD.md` (linhas 23 a 25) e a skill trazem `Tela:`, `Mock:` e `Referências:` (`TestDiscoverPRDLinesInTemplateSkillAndAgent`).
  - R9: honrada, só como texto. A escrita sem teto só na pasta do mock está nas três frases (`.agents/product-discovery.md`, `.commands/discover.md`, skill), presas por `TestDiscoverMockWriteIsUnlimitedOnlyInsideTheMockFolder`; não há hook que a imponha, como o PRD já dizia.
  - R10, R11, R12, R13: honradas no texto. Busca por `gh search code` e leitura por `gh api` sem pergunta, "referência não buscada: <motivo>", clone, tarball e `git fetch` remoto só com ok que nomeia o repositório, até 3 referências com seis campos, "nenhuma referência útil" (`TestDiscoverReferencesAreSearchedByGhWithSixFields`). Nada disso foi exercitado contra o GitHub.
  - R17: honrada. Cada fatia levou as suas docs no próprio PR (ver Docs). Fatia B: clone limpo ok, só do registro (relato do Coordenador); só testes de `internal/kit` mudaram, sem código de produção novo.
  - R18: honrada. A linha 3 do `discover.md` segue `description:` (`TestDiscoverKeepsDescriptionOnLine3AfterMediaTools`); `docs/contrato.md` §3 ganhou a chave `media_tools` e `local.yaml.example` a mostra.
  - R19: honrada. O PRD-040 estava entregue na 1.19.0 antes da fatia A.
  - R20: honrada. O `/dh:setup` detecta por `command -v hyperframes`, `command -v remotion` ou `node_modules/.bin/remotion`, sem instalar nem rodar `npx`, e grava só a chave `media_tools` (`.commands/setup.md:24`); o `/dh:doctor` segue `writes: nenhum` e só relata (`.commands/doctor.md:9`); o `dh` não lê a chave (`TestSetupDetectsMediaToolsAndWritesOnlyTheKey`, `TestDoctorReportsMediaToolsReadOnly`, `TestMediaToolsKeyIsDocumentedInContractAndExample`).
  - R21: honrada. O discover só oferece a ferramenta quando `media_tools` a lista, o dono pode ficar com o HTML estático, e com a chave vazia ou ausente não a menciona (`TestDiscoverOffersMediaToolOnlyWhenListed`).
- **Tickets**:
  - PRD-039-A (backend): 1.20.0, PR #137 (d2419d2). Dúvida r1 request changes (2 Major, 2 Minor: `auto.md` sem os gates, falta do teste de prosa, apagamento sem guarda de `global` vazio, formato de saída do agente), tratada na fatia (`tasks/PRD-039-A/reports/doubt-opencode-1.md`). Code r1 request changes (1 Major, 2 Minor; `auto.md:16`), r2 approve sem achados (`tasks/PRD-039-A/reports/code-opencode-1.md` e `code-opencode-2.md`).
  - PRD-039-TA (teste): 8 testes de prosa em `internal/kit/discover_mock_prose_test.go`; QA aprovado. Só do registro: a pasta da tarefa não guarda relatório de QA.
  - PRD-039-B (backend): 1.21.0. Dúvida r1 request changes (1 Major: sem teste de prosa de `media_tools`; 1 Minor: Status do PRD defasado), tratada pelo TB e por este fechamento (`tasks/PRD-039-B/reports/doubt-opencode-1.md`). Revisão de código da B: ver o relatório da PR.
  - PRD-039-TB (teste): 5 testes de prosa em `internal/kit/media_tools_prose_test.go`, 6 mutações pegas, clone limpo ok. Só do registro (relato do Coordenador): a pasta da tarefa não guarda relatório de QA.
- **Docs**: `.commands/discover.md`, `.commands/auto.md`, `.commands/setup.md`, `.commands/doctor.md`, skill `requirements-discovery`, `.agents/product-discovery.md`, `templates/PRD.md`, `docs/contrato.md` §3, `.skills/external-clis/references/local.yaml.example`, `docs/tutorial.html`, `docs/glossario.md` §2 (mock e tela), `CHANGELOG.md` (1.20.0 e 1.21.0), `docs/roadmap.html` (um card por fatia). O orçamento do `discover` na tabela do `/dh:auto` foi medido à mão (5350 bytes na A, 5750 na B); nenhum teste o confere.
- **Fora de escopo**: tudo o que o Apêndice lista, e ainda subcomando `dh` para criar ou apagar o mock, hook que imponha o limite de escrita do `product-discovery`, o `dh decidir` (cartão 490) e o doctor gravando `media_tools`. Limites da prova: só prosa e testes de prosa; nenhum fluxo real do discover com mock nem do setup ou doctor com ferramenta de mídia foi rodado em sessão.
