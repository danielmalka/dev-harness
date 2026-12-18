# PRD-040 · Dados sempre globais: o que vive na pasta global do projeto em qualquer modo

| Campo | Valor |
|---|---|
| Status | entregue em 1.19.0 |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-16 / 2026-12-18 |
| Tickets | PRD-040-AD, PRD-040-A, PRD-040-TA (A, 1.17.0); PRD-040-B, PRD-040-TB (B, 1.18.0); PRD-040-C, PRD-040-TC (C, 1.19.0); plano em `PRD-040/PLAN.md` |
| Origem | decisão do dono de 2026-12-16 ("independente do modo de harness, seja repo ou global, algumas coisas sempre vão para o global"); ordem nova aceita pelo dono ("1) Concordo com essa ordem nova") |
| Depende de | ADR-007 (resolução do harness dir), ADR-017 (contrato 1.0: campo novo no JSON é minor), ADR-011 (pt-BR) |
| Relacionados | PRD-039 (mock do discover) passa a depender deste PRD; PRD-038 (`dh decidir`) já grava em `docs/decisoes/`; `dh abrir` (PRD-041) e Tester (PRD-042) vêm depois |

Termos: **pasta global do projeto** é `<home>/projects/<nome>/`, com `<nome>` o nome registrado do projeto em `config.yaml`. **Harness dir** é a pasta que o resolvedor devolve: `<repo>/.harness/` no modo `repo`, a pasta global do projeto no modo `global`. **Sempre global** é o dado que o kit grava na pasta global do projeto em qualquer modo. **Sugerido para o git** é o dado que o kit recomenda versionar no modo `repo`, sem exigir.

## 1. Problema

O dono quer uma prática única: alguns dados do projeto vão sempre para a pasta global, também quando o harness dir mora no repositório. Hoje o kit decide isso caso a caso e sem regra escrita. No modo `repo`, o dado que não devia ir ao git (mock, prompt, caminho da máquina) cai na árvore do projeto.

Fatos lidos em 2026-12-16:

- O resolvedor devolve só um harness dir: `<repo>/.harness/` vence a pasta global (`internal/harness/resolve.go:34-48`). No modo `repo`, o `dh` não devolve o caminho da pasta global do projeto.
- Dois dados já são sempre globais, cada um por um caminho próprio e sem regra comum: `pdocs` em `<home>/projects/<nome>/pdocs` (`internal/harness/pdocs.go:9-14`) e o `TRIAGE.md` em `<home>/metrics/<nome>/` (`internal/harness/metrics.go:7-24`). `dh harness-path --json` já devolve `pdocs` e `metrics` nos dois modos (`cmd/dh/main.go:516-537`; `docs/contrato.md:89`).
- O pacote cego mora fora do repositório, na pasta temporária do sistema, modo 700 e arquivos 600 (`internal/blindpack/blindpack.go:48`, `:239-253`; `docs/contrato.md:80`).
- O PRD-039 (rascunho) põe o mock em `<harness dir>/tasks/<id>/mock/` (R5). No modo `repo`, isso cai dentro do repositório; o critério 3 do PRD-039 (nenhum `git status` mostra o mock) falharia.
- `local.yaml` guarda caminhos de binário da máquina e slugs de modelo (`.skills/external-clis/SKILL.md:157-159`). Só ele deve ficar fora do git (`.commands/setup.md:45`), mas não existe regra que o mande para fora.
- `IsHarness` trata a pasta global como "só pdocs" quando ela tem `pdocs/` e nenhum registro (`internal/harness/pdocs.go:16-27`); `resolveIn` e o `doctor` usam essa função (`internal/harness/resolve.go:45`, `internal/doctor/harness.go:68`). Uma pasta global com dado novo e sem `pdocs/` passaria por harness dir.
- Não há template `DECISIONS.md` em `templates/`. As skills `document-review` (linha 70), `code-review` (linha 85) e `regression-testing` (linha 55) citam `docs/DECISIONS.md` como exemplo de documento de projeto consumidor, "ou os equivalentes do projeto". As decisões do kit vivem em `docs/adr/`; o PRD-038 acrescenta `docs/decisoes/` (só com `--gravar`). O template `templates/ADR.md` e a pasta `adr/` do harness dir já existem (`docs/contrato.md:149`).

Hipóteses (não verificadas):

- Nenhum projeto consumidor depende hoje de ler `local.yaml` no repositório. Seria falsa se algum fluxo ou documento do dono apontar para `<repo>/.harness/local.yaml`; o planejador confere por `grep` antes da fatia C.
- O dono já tem `~/.harness` em `additionalDirectories` (ADR-007, sonda H1), mesmo em projeto no modo `repo`. Seria falsa se a escrita do mock for negada ou pedir permissão.

## 2. Solução

O kit passa a ter uma regra com três classes de dado e um caminho que chega a quem precisa nos dois modos. Uma capacidade, em três fatias, uma minor cada.

### Inventário e classe recomendada

| Dado | Onde grava hoje (evidência) | Classe recomendada | Motivo |
|---|---|---|---|
| `pdocs/` | pasta global, nos dois modos (`pdocs.go:9-14`) | sempre global | página de aprovação e docs internas; já vale |
| `TRIAGE.md` | `<home>/metrics/<nome>/` (`metrics.go:7-24`) | sempre global, lido pelo campo `metrics` (fica onde está) | registro de pedidos do dono; já vale; mover quebraria o contrato (`docs/contrato.md:146`) |
| Pacote cego e pedido do dono | pasta temporária, 700/600 (`blindpack.go:48`) | fora do repo e fora desta regra (fica onde está) | efêmero, contém o pedido; apagado em 24 h (`docs/contrato.md:80`) |
| `local.yaml` | harness dir (`external-clis/SKILL.md:157`) | sempre global, na pasta global (fatia C) | caminho de binário e modelo da máquina; não serve a outro clone |
| Mocks do PRD-039 | PRD-039 R5: `tasks/<id>/mock/` | sempre global, em `mocks/<id>/` da pasta global | descartável; nunca ao git; o PRD-039 consome `<global>/mocks/<id>/` (dependência) |
| `MEMORY.md`, `EPOCHAL.md` | harness dir | segue o modo | estado da sessão; só o Coordenador escreve (`AGENTS.md:12`) |
| `tasks/<id>/` e relatórios | harness dir (`context-handoff/SKILL.md:69`; `plan.md:9`) | segue o modo (decidido pelo dono, 2026-12-16) | pode levar prompt e texto do dono; não é sugerido ao git |
| `RISKS.md` | harness dir | segue o modo; sugerido para o git | incidente e prevenção valem ao time |
| `FACTS.md` | harness dir (`AGENTS.md:13`) | segue o modo; sugerido para o git | fato com evidência de código, sem segredo; nunca na raiz |
| `REPO-MAP.md` | harness dir (`AGENTS.md:21`) | segue o modo; sugerido para o git | mapa do repositório; vale ao time |
| `project.yaml` | harness dir | segue o modo; sugerido para o git | comandos e revisores do projeto; o `setup` confere que não leva segredo |
| `adr/` (decisões do projeto consumidor) | harness dir (`docs/contrato.md:149`) | segue o modo; sugerido para o git | decisão durável; é o "DECISIONS" do dono (decidido pelo dono, 2026-12-16) |
| `docs/decisoes/*.json` do PRD-038 | repositório, só com `--gravar` (PRD-038 R29) | fora do harness dir; já no git por decisão do dono | cópia que o dono pediu; não muda |

No modo `global`, a pasta global do projeto é o harness dir: "sempre global" e "segue o modo" apontam para a mesma pasta, e nada muda. A regra só altera o modo `repo`: o dado "sempre global" não entra em `<repo>/.harness/`, e o kit sugere, sem exigir, o que versionar de lá. Cada dado "sempre global" tem o seu campo de caminho em `dh harness-path --json`: `global` (`mocks/`, `local.yaml`), `pdocs` e `metrics` (`TRIAGE.md`).

### Fatias

- **A. Caminho e regra (código e contrato).** `dh harness-path --json` ganha o campo `global`: o caminho absoluto de `<home>/projects/<nome>/` nos dois modos, sem criar a pasta. A emenda ao ADR-007, a linha do `AGENTS.md` e o `docs/contrato.md` entram no mesmo PR. `IsHarness` passa a tratar como "só dado global" a pasta com apenas os nomes sempre globais (`pdocs/`, `mocks/` e `local.yaml`).
- **B. Texto do kit (sugestão e alinhamento).** O `/dh:setup` lembra `additionalDirectories` também no modo `repo` e imprime, no relatório, a lista "sugerido para o git" (sem escrever `.gitignore`). As três skills que citam `docs/DECISIONS.md` passam a citar `docs/adr/` e `docs/decisoes/`, no lugar de `docs/DECISIONS.md` (decisão do dono Q2: o kit não cria `DECISIONS.md`).
- **C. `local.yaml` global (texto do kit, sem código novo no `dh`).** O Coordenador lê e escreve `local.yaml` na pasta global (caminho do campo `global`). No modo `repo`, ele lê o arquivo antigo `<repo>/.harness/local.yaml` como recuo, avisa uma vez e o copia para a pasta global com `cp` e `cmp`, sem apagar a origem. O subcomando `dh` não lê `local.yaml` (`docs/contrato.md` §3) e não ganha subcomando novo. Decidido pelo dono em 2026-12-16 (Q1).

### Aceite por fatia (lista fechada)

**Fatia A**

1. Quando o projeto está no modo `repo` e registrado, então `dh harness-path --json` traz `global` com o caminho de `<home>/projects/<nome>/`, e os campos `mode`, `dir`, `pdocs`, `metrics`, `defaults` e `linked_worktree` não mudam. [requirement]
2. Quando o projeto está no modo `global`, então `global` é igual a `dir`. [requirement]
3. Quando o projeto está no modo `none`, então `global` vem `""` (decidido pelo dono, 2026-12-16, Q4). [requirement]
4. Quando a pasta global tem só `pdocs/`, `mocks/` e `local.yaml` (em qualquer combinação, ao menos um), então `IsHarness` devolve falso, o `dh link` não avisa e o `doctor` não acusa harness duplicado. [requirement]
5. Quando um worktree vinculado roda o comando, então `global` é o mesmo do checkout principal. [requirement]

**Fatia B**

1. Quando o `/dh:setup` termina no modo `repo`, então o relatório lista os arquivos "sugerido para o git" e os "sempre globais", e o Coordenador não edita `.gitignore` além da linha `.worktrees/` que já edita. [requirement]
2. Quando o `/dh:setup` termina no modo `repo`, então o Coordenador lembra o dono de acrescentar `~/.harness` a `additionalDirectories`, como já faz no modo `global`. [requirement]
3. Quando a fatia B entra, então `.skills/document-review`, `.skills/code-review` e `.skills/regression-testing` citam `docs/adr/` e `docs/decisoes/`, e `grep -rn "DECISIONS.md" .skills docs templates` não acha a menção antiga. [requirement]

**Fatia C**

1. Quando `local.yaml` existe na pasta global, então o Coordenador o lê e ignora o da árvore do repositório. [requirement]
2. Quando só `<repo>/.harness/local.yaml` existe, então o Coordenador o lê, avisa o dono uma vez, em uma linha, o caminho novo, e não apaga nem move o arquivo. [requirement]
3. Quando o dono aceita a cópia, então o Coordenador copia o arquivo para a pasta global com `cp`, confere com `cmp` e deixa a origem para o dono apagar. [suggestion]

## 3. Regras

### Gerais

- R1 Todo dado novo que o kit grava no harness dir deve ter classe (sempre global, segue o modo, sugerido para o git) na tabela do `docs/contrato.md` e no ADR-007 (emenda). Dado sem classe não deve entrar.
- R2 O PRD, os docs e os registros do kit ficam em pt-BR (ADR-011); commits, código e comentários ficam em inglês.
- R3 Cada fatia deve sair numa minor própria. A fatia A toca `cmd/` e `internal/`, então leva a prova de clone limpo (`AGENTS.md`); as fatias B e C fecham com `dh validate` e `go run ./cmd/dh build` sem diferença em `dist/`.
- R4 Cada fatia deve levar as suas docs no mesmo PR e remover os restos que torna obsoletos; nenhum PR só de docs.
- R5 Nenhuma fatia pode depender do mod do Claude Code nem de ferramenta que só exista num adaptador (portabilidade, `AGENTS.md`).

### Caminho global

- R6 Quando `dh harness-path --json` roda, então o campo `global` deve vir nos três modos, com o valor da §2 (fatia A, itens 1 a 3). O campo `global` não deve criar pasta.
- R7 Os campos existentes de `harness-path --json` não devem mudar de nome, tipo nem valor. O campo novo é uma minor (ADR-017); `docs/contrato.md` §2 e `internal/kit/contrato_test.go` mudam no mesmo PR.
- R8 Quando o nome do projeto é inválido ou não há `<home>`, então `global` deve vir `""`, como `pdocs`.
- R9 Na fatia A, `IsHarness` não deve contar como harness dir a pasta global que tem só os nomes `pdocs/`, `mocks/` e `local.yaml` (ao menos um; a pasta vazia continua contando, como hoje). O teste cobre cada nome sozinho, as combinações e uma pasta com um registro (`MEMORY.md`, `project.yaml`, `tasks/`, `prd/`), que volta a marcar harness. Assim o `local.yaml` fora da pasta do modo não quebra a detecção (resolvedor, `dh link` e `doctor`) antes nem depois da fatia C.
- R10 A lista de nomes de topo da pasta global do projeto deve ficar no `docs/contrato.md`: `pdocs/`, `mocks/` e `local.yaml` (usado pela fatia C). O conteúdo de `mocks/` fica livre (como `tasks/`).

### Classes

- R11 Dado "sempre global" não deve ser gravado dentro de `<repo>/.harness/` nem em outro caminho da árvore do repositório, em nenhum modo.
- R12 O kit não deve gravar segredo nem prompt do dono em arquivo "sugerido para o git". Prompt do dono, caminho de binário e mock não entram nessa classe.
- R13 O kit não deve exigir, nem escrever sozinho, a versão de arquivo no git. A classe "sugerido" vira texto no relatório do `/dh:setup` e na tabela do contrato; o dono decide (ADR-007: versionar é decisão do time).
- R14 O `RISKS.md` e o `FACTS.md` continuam com escrita só do Coordenador e `FACTS.md` nunca na raiz nem no modo `none` (`AGENTS.md:12-13`). A classe "sugerido para o git" não muda quem escreve.
- R15 O `TRIAGE.md` e o pacote cego não devem mudar de lugar nesta entrega. O `TRIAGE.md` continua em `<home>/metrics/<nome>/`, lido pelo campo `metrics`; ele é "sempre global" sem estar na pasta global do projeto.
- R15a Quando uma skill ou comando do kit grava um dado "sempre global", então ele deve pegar o caminho no campo de `dh harness-path --json` que o dado tem (`global` para `mocks/` e `local.yaml`, `pdocs`, `metrics`), nunca digitado nem inferido.

### Migração

- R16 Nenhuma fatia pode apagar nem sobrescrever dado do dono. Mover é copiar, conferir igual e deixar a origem; o Coordenador avisa em uma linha o caminho de origem e o de destino. A cópia do `local.yaml` é do Coordenador, na primeira leitura do arquivo antigo no modo `repo` (`.skills/external-clis`), por `cp` e `cmp`; nenhum subcomando do `dh` a faz.
- R17 Um projeto que já está no modo `repo` deve continuar funcionando sem passo manual: o Coordenador lê como recuo, com aviso, o dado que ainda está no lugar antigo, até o dono o mover. Hoje só o `local.yaml` entra aqui.
- R18 Quando a pasta global do projeto não existe no modo `repo`, então o primeiro uso que grava dado "sempre global" a cria com modo 700 (como `EnsureHome` faz com `projects/`) e avisa. `harness-path` não a cria.

### DECISIONS.md

- R19 O kit não deve criar `DECISIONS.md` nem `templates/DECISIONS.md` (decidido pelo dono em 2026-12-16, Q2).
- R20 Na fatia B, a menção a `docs/DECISIONS.md` nas skills `document-review`, `code-review` e `regression-testing` deve virar `docs/adr/` e `docs/decisoes/` nas três, e não deve sobrar a menção antiga em `.skills/`, `docs/` ou `templates/` (premissa de limpeza, `AGENTS.md`).

## 4. Docs

- `docs/adr/ADR-007-harness-global.md`: emenda escrita pelo `architect` (skill `architecture-decisions`), com a regra "sempre global em qualquer modo", as três classes e o campo `global`; ou ADR novo, a critério do `architect`, com a linha `Alterado por` no ADR-007 (fatia A).
- `AGENTS.md`: linha nova em "Regras vigentes", curta, com a regra e o ponteiro para o ADR; ajuste na linha "Harness dir" para citar o campo `global` (fatia A).
- `docs/contrato.md`: §2 (linha de `dh harness-path` com `global`), §4 (tabela de caminhos e nomes de topo da pasta global, com `mocks/`), classe de cada dado; mais `internal/kit/contrato_test.go` e `cmd/dh/main.go` (fatia A); `local.yaml` na §4 (fatia C).
- `CHANGELOG.md`: uma entrada por fatia (campo novo é minor).
- `.commands/setup.md`: lembrete de `additionalDirectories` no modo `repo` e a lista "sugerido para o git" (fatia B).
- `.skills/external-clis/SKILL.md` e `.skills/external-clis/references/local.yaml.example`: caminho do `local.yaml`, recuo, aviso e cópia (fatia C).
- `internal/harness/pdocs.go` e `internal/doctor/harness.go`: `IsHarness` e o teste (fatia A).
- `.skills/document-review/SKILL.md`, `.skills/code-review/SKILL.md`, `.skills/regression-testing/SKILL.md`: alinhar a menção a `docs/DECISIONS.md` (fatia B).
- `docs/glossario.md` §7 e `internal/kit/rotulos_test.go`: o termo "pasta global do projeto", se o planejador julgar que agentes o leem.
- `docs/tutorial.html`: a seção do modo `repo` e `global`, se citar onde ficam os dados (a conferir).

## Apêndice

### Fora de escopo

- Mover `TRIAGE.md` para a pasta global do projeto (fica em `metrics/`) e mover o pacote cego.
- Mover `MEMORY.md`, `EPOCHAL.md`, `tasks/`, `prd/` ou relatórios para a pasta global (decisão do dono Q3: `tasks/` segue o modo).
- Escrever `.gitignore` ou exigir versionamento (R13); `dh` com flag de git.
- Fatiar `dh decidir` ou o mock em si (PRD-038, PRD-039); a regra só diz onde o mock mora.
- Compartilhar a pasta global entre máquinas ou entre WSL e Windows (ADR-007: um `<home>` por ambiente).
- Eval paga, sonda nova ou telemetria (só a pedido do dono).

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Não fazer regra; cada PRD decide onde grava | É o estado de hoje: o PRD-039 já cairia no repositório no modo `repo`. |
| Mover tudo para a pasta global (fim do modo `repo`) | Contraria o ADR-007 (o time compartilha memória só no modo `repo`) e o dono não pediu. |
| `dh harness-path --json` mudar `dir` para a pasta global | Quebra o contrato 1.0 (major). |
| Campo novo só em outro subcomando (`dh global-path`) | Cria comando público novo para um dado que cabe no JSON que o mod e os comandos já leem. |
| `.gitignore` escrito pelo kit | Contraria o limite do `/dh:setup` e o ADR-007; o dono decide o que versiona. |

### Riscos e decisões

- Risco: a pasta global sem `pdocs/` ou com só `mocks/` ou `local.yaml` passa por harness dir e dispara aviso falso de duplicidade · mitigação: R9 e o teste da fatia A.
- Risco: a escrita do mock fora do projeto pede permissão no modo `repo` · mitigação: aceite B item 2; hipótese 2 a conferir.
- Risco: dois repositórios com o mesmo nome de pasta dividem a pasta global · mitigação: o nome vem do registro (`dh link` recusa conflito, `docs/contrato.md:90`); o modo `none` não tem pasta (decisão Q4).
- Nota de verificação: o texto do contrato foi lido, mas `go test ./...` não foi rodado; as linhas citadas são de 2026-12-16 na `main`.

**Decidido pelo dono em 2026-12-16** ("Segue com suas recomendações para todas as 4 perguntas."):

- Q1, `local.yaml`: vai para a pasta global, com leitura de recuo do arquivo antigo, aviso e cópia sem apagar (fatia C, R16, R17).
- Q2, `DECISIONS.md`: o kit não cria o arquivo; a fatia B alinha as três skills a `docs/adr/` e `docs/decisoes/` (R19, R20).
- Q3, `tasks/<id>/` e relatórios: seguem o modo, fora do git sugerido (tabela da §2).
- Q4, modo `none`: `global` vem `""` (aceite A item 3, R8).

## Resumo executado

- **Entregue**: a regra "dados sempre globais" em três fatias de uma minor cada (A 1.17.0: campo `global` em `dh harness-path --json` e `IsHarness` que ignora a pasta só com dado global; B 1.18.0: relatório do `/dh:setup` com as listas de classes e alinhamento das três skills a `docs/adr/` e `docs/decisoes/`; C 1.19.0: `local.yaml` lido e gravado na pasta global, com recuo ao arquivo antigo), como a Solução descreve. Nenhuma regra ficou sem honrar.
- **Regras**:
  - R1: honrada. As três classes e o inventário estão na emenda do ADR-007 §9 (ticket PRD-040-AD); a tabela do `docs/contrato.md` §4 marca os dados sempre globais da pasta global (`pdocs/`, `mocks/`, `local.yaml`) e o `TRIAGE.md`. Nenhum dado novo de harness dir entrou nas três fatias.
  - R2, R4: honradas. Texto do kit em pt-BR; cada fatia levou as suas docs no próprio PR e removeu os restos que tornou obsoletos: a menção antiga a `docs/DECISIONS.md` no `docs/roadmap.html`, achada na r1 do TB e corrigida, e as ressalvas "até a 1.19.0" nas skills. Evidência: `tasks/PRD-040-TB/reports/qa-1.md` e `qa-3.md`; `tasks/PRD-040-TC/reports/qa-3.md` (coerência).
  - R3: honrada. Uma minor por fatia (1.17.0, 1.18.0, 1.19.0; `CHANGELOG.md`). Clone limpo com sha256 igual na A (`tasks/PRD-040-TA/reports/qa-4.md`) e, por escolha do QA, também na B e na C (`tasks/PRD-040-TB/reports/qa-4.md`, `tasks/PRD-040-TC/reports/qa-3.md`); `dh validate` e `go run ./cmd/dh build` sem diferença em `dist/`.
  - R5: honrada. Só texto portátil e o campo do `dh`; nenhum arquivo de `adapters/**/hooks/` mudou (`tasks/PRD-040-TA/reports/qa-4.md`, caminho crítico).
  - R6 a R8, R10: honradas (fatia A). `global` nos três modos, `""` no `none` ou com nome inválido, sem criar pasta; campos antigos intactos; nomes de topo no `docs/contrato.md` §4 (`tasks/PRD-040-TA/reports/qa-1.md` a `qa-4.md`, APPROVED; `tasks/PRD-040-A/reports/code-opencode-2.md` e `code-opencode-3.md`, approve).
  - R9: honrada, com leitura registrada. `IsHarness` não conta a pasta só com `pdocs/`, `mocks/` e `local.yaml`; um registro volta a marcar harness (`internal/harness/pdocs.go:17-33`, testes do TA). O critério 4 da fatia A diz que o `dh link` "não avisa"; o aviso "não tem marcador de harness" já existia (PRD-017 R2) e continua para a pasta só com dado global no modo `none`. A leitura do Coordenador: "não avisa" quer dizer "não acusa harness duplicado". A revisão `tasks/PRD-040-A/reports/code-opencode-1.md` levantou isso como Major; o Coordenador o manteve como intencional (`docs/contrato.md` §2, linha do `dh link`). Ponto de atenção para o dono: outra leitura é mudança de comportamento e vira emenda a este PRD.
  - R11, R15a: honradas. O `local.yaml` e o `mocks/` ficam fora da árvore; as skills e comandos pegam o caminho no campo `global` (`.skills/external-clis/references/coordenador.md:10`, `.commands/build.md:33`, `.commands/setup.md:18`; `tasks/PRD-040-C/reports/code-opencode-2.md`, approve).
  - R12, R13, R14: honradas. O setup só lista as classes e não escreve `.gitignore` além de `.worktrees/` (`.commands/setup.md:18`); prompt, caminho de binário e mock ficam fora da lista "sugerido"; quem escreve `RISKS.md` e `FACTS.md` não mudou (`tasks/PRD-040-TB/reports/qa-4.md`; `tasks/PRD-040-B/reports/code-opencode-3.md`, approve).
  - R15: honrada. `TRIAGE.md` fica em `<home>/metrics/<nome>/` e o pacote cego não mudou de lugar.
  - R16, R17, R18: honradas no texto. O Coordenador lê o arquivo antigo como recuo, avisa uma vez, copia por `cp -n` com `cmp`, deixa a origem, e cria a pasta global com `mkdir -m 700` antes da cópia (`.skills/external-clis/references/coordenador.md:10`; `tasks/PRD-040-TC/reports/qa-2.md` e `qa-3.md`, APPROVED, com mutações: `mkdir` depois do `cp`, `cmp` sem aspas). Limitação: ver "Limitação de prova" abaixo.
  - R19, R20: honradas. Não sobra menção antiga a `DECISIONS.md` em `.skills`, `.commands`, `.agents`, `templates` nem em `docs` fora de `docs/prd` e `docs/adr` (o `TestNoDecisionsMdLeftoverAndNoTemplate` exclui essas duas pastas de propósito: o PRD e o ADR-007 citam o nome para dizer que o kit não o cria); as três skills citam `docs/adr/` e `docs/decisoes/` (`tasks/PRD-040-TB/reports/qa-3.md` e `qa-4.md`).
- **Tickets**:
  - PRD-040-AD (architect): emenda do ADR-007 §9 e linha do `AGENTS.md`, na PR #134, v1.17.0; sem pasta de relatórios, evidência no ADR e no `AGENTS.md`.
  - PRD-040-A (backend): PR #134, v1.17.0 (main 98d8665, tag `v1.17.0`). Code r1 request changes (1 Major, tratado como intencional e registrado na R9, mais 2 Minor corrigidos), r2 e r3 approve (`tasks/PRD-040-A/reports/code-opencode-1.md` a `code-opencode-3.md`).
  - PRD-040-TA (teste): QA r1 a r4 APPROVED (`tasks/PRD-040-TA/reports/qa-1.md` a `qa-4.md`).
  - PRD-040-B (harness-maintainer): PR #135, v1.18.0 (main 2a7c63b, tag `v1.18.0`). Code r1 request changes, r2 e r3 approve (`tasks/PRD-040-B/reports/code-opencode-1.md` a `code-opencode-3.md`).
  - PRD-040-TB (teste): QA r1 REJECTED (menção antiga a `docs/DECISIONS.md` no roadmap, corrigida), r3 e r4 APPROVED (`tasks/PRD-040-TB/reports/qa-1.md`, `qa-3.md`, `qa-4.md`; não há `qa-2.md` na pasta).
  - PRD-040-C (harness-maintainer): este PR, v1.19.0. Code r1 request changes (4 Major, 1 Minor), r2 approve (`tasks/PRD-040-C/reports/code-opencode-1.md` e `code-opencode-2.md`). Caminho crítico: a fatia toca `.skills/external-clis/**`; o merge espera o ok explícito do dono.
  - PRD-040-TC (teste): QA r1 REJECTED, r2 e r3 APPROVED (`tasks/PRD-040-TC/reports/qa-1.md` a `qa-3.md`).
- **Limitação de prova**: os critérios de comportamento do Coordenador da fatia C só têm teste de prosa em `internal/kit/dados_globais_prose_test.go` nos critérios 2 a 4 (recuo com aviso de uma linha, `cp -n` com `cmp` e origem deixada, pasta global com modo 700). O critério 1 (ler o `local.yaml` da pasta global e ignorar o da árvore) não tem teste algum que afirme a precedência; os testes só conferem que os leitores citam o campo `global`. Em nenhum critério alguém rodou o fluxo real em sessão.
- **Docs**: `README.md` (tabela "O que o kit grava e onde", desinstalação), `docs/tutorial.html` (seções do `local.yaml`, do modo `repo`, de `dh link` e `dh harness-path --json`), `docs/contrato.md` §2, §3 e §4, ADR-007 §9 e ADR-008 (emendas), `AGENTS.md`, `CHANGELOG.md` (1.17.0, 1.18.0, 1.19.0), `docs/roadmap.html` (um card por fatia), `.commands/setup.md`, `.commands/build.md`, `.skills/external-clis/` e `.skills/project-onboarding/SKILL.md`. `docs/glossario.md` §7 sem inclusão.
- **Fora de escopo**: tudo o que o Apêndice lista, e ainda um subcomando `dh` para ler ou copiar o `local.yaml`, mover `tasks/<id>/` à pasta global, `DECISIONS.md`, o PRD-039 (mock do discover) e `dh abrir` e o Tester. Decisão do dono ainda aberta: a leitura do critério 4 da fatia A (R9), acima.
