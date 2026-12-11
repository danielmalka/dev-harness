# Contrato da 1.0 · superfície congelada

Esta é a lista exata do que congelou na 1.0.0 ([ADR-017](adr/ADR-017-contrato-1.0.md)). O que está aqui só muda com quebra numa versão maior (2.0). O que não está aqui é livre: agentes, skills, texto interno, mensagens de erro e o que for marcado como experimental ou interno.

Cada item traz o fato (arquivo:linha) de onde vem. Base: 0.65.0.

O teste `internal/kit/contrato_test.go` confere as seções 1 e 2 contra `.commands/` e contra o `usage()` do `dh` (`cmd/dh/main.go`). Quebra o teste: um arquivo novo, removido ou renomeado em `.commands/`; uma marca experimental além dos três; um subcomando novo, removido ou renomeado no `usage()`; e qualquer mudança no texto de uso de um subcomando no `usage()` ou no uso completo do `dh memory` (`memUsage`, com `--file`, `--expect` e `--from`). O teste não confere saídas, tokens, códigos de saída, campos do JSON nem chaves dos YAML. As linhas que começam com `- \`/dh:`, `- \`dh ` e `- Uso completo do` têm forma fixa, porque o teste as lê.

## 1. Comandos `/dh:*`

Estável congela o nome e as formas de argumento citadas. Experimental pode mudar ou sair numa versão menor. Os comandos marcados "manual" têm `disable-model-invocation: true`: só o dono os dispara.

- `/dh:auto` — estável. Encadeia discover, plan, build, secure, review e release. Fato: `.commands/auto.md:5`.
- `/dh:build` — estável. Implementa uma fatia com QA e revisão. Fato: `.commands/build.md:5`.
- `/dh:consolidate-memory` — estável. Manual. Arquiva o `MEMORY.md` no `EPOCHAL.md`. Fato: `.commands/consolidate-memory.md:5,10`.
- `/dh:discover` — estável. Pedido vago vira resumo com aceite. Fato: `.commands/discover.md:5`.
- `/dh:doctor` — estável. Diagnóstico do kit, do runtime e do projeto. Fato: `.commands/doctor.md:5`.
- `/dh:document` — estável. Docs de uso e operação, e os pdocs. Precisa de Bash e Python 3. Fato: `.commands/document.md:5`.
- `/dh:dream` — experimental. Manual. Propõe checagens para achados repetidos; grava propostas, sem uso medido. Fato: `.commands/dream.md:5,10`.
- `/dh:fix` — estável. Reproduz, diagnostica e corrige com evidência. Fato: `.commands/fix.md:5`.
- `/dh:handoff` — estável. Estado para a próxima sessão. Fato: `.commands/handoff.md:5`.
- `/dh:improve` — experimental. Manual. Melhora o próprio kit; só serve num checkout do kit. Fato: `.commands/improve.md:5,9,10`.
- `/dh:plan` — estável. Divide o trabalho em fatias, com a página de aprovação nos pdocs (Bash e Python 3). Fato: `.commands/plan.md:5`.
- `/dh:plan-loop` — experimental. Planos concorrentes em ondas com CLIs externas; depende de CLIs de terceiros. Fato: `.commands/plan-loop.md:5`.
- `/dh:refactor` — estável. Muda a estrutura provando o comportamento. Fato: `.commands/refactor.md:5`.
- `/dh:release` — estável. Manual. Pacote de prontidão de release, sem ação remota. Fato: `.commands/release.md:5,10`.
- `/dh:resume` — estável. Reconcilia o handoff com a árvore. Fato: `.commands/resume.md:5`.
- `/dh:review` — estável. Revisão de correção e especificação. Fato: `.commands/review.md:5`.
- `/dh:secure` — estável. Revisão de segurança, só leitura. Fato: `.commands/secure.md:5`.
- `/dh:setup` — estável. Manual. Perfil do projeto e registros. Fato: `.commands/setup.md:5,10`.
- `/dh:understand` — estável. Mapeia o código de uma pergunta, só leitura. Fato: `.commands/understand.md:5`.
- `/dh:verify` — estável. Checagens de aceite em matriz. Fato: `.commands/verify.md:5`.

Formas de argumento congeladas:

- `/dh:review pr <n>`: `pr` só como primeiro token exato, seguido de dígitos. Fato: `.commands/review.md:5,27`.
- `/dh:review feature PRD-<n>`: o argumento inteiro é exatamente `feature PRD-<dígitos>`. Fato: `.commands/review.md:19`.
- `/dh:setup bootstrap`. Fato: `.commands/setup.md:5,26`.

O resto do texto de argumento de cada comando (`argument-hint`) é orientação, não contrato.

## 2. Subcomandos do `dh`

Público congela o nome, as flags do uso, os códigos de saída, os tokens e os campos do `--json`. Interno pode mudar ou sair numa versão menor. O uso abaixo é o trecho exato do `usage()` (`cmd/dh/main.go:423-425`); os públicos vêm antes de `; internos:`.

- `dh memory` — público. Uso: `memory <hash|write>`. Fato: `cmd/dh/main.go:167-249`.
- `dh facts check` — público. Uso: `facts check [pasta-do-projeto]`. Fato: `cmd/dh/main.go:251-296`.
- `dh snapshot prune` — público. Uso: `snapshot prune [--days N]`. Fato: `cmd/dh/main.go:72-84,427-439`.
- `dh doctor` — público. Uso: `doctor [pasta-do-plugin-ou-raiz-do-kit]`. Fato: `cmd/dh/main.go:32-41`, `internal/doctor/doctor.go:24-78`.
- `dh harness-path` — público. Uso: `harness-path [pasta] [--json]`. Fato: `cmd/dh/main.go:480-534`.
- `dh link` — público. Uso: `link [nome] [--off] [pasta] [--json]`. Fato: `cmd/dh/main.go:544-583`.
- `dh projects` — público. Uso: `projects [--json]`. Fato: `cmd/dh/main.go:585-615`.
- `dh config` — público. Uso: `config [--json]`. Fato: `cmd/dh/main.go:626-663`.
- `dh config set` — público. Uso: `config set <chave> <valor>`. Fato: `cmd/dh/main.go:626-647`, `internal/harness/config_set.go:9-23`.
- `dh config unset` — público. Uso: `config unset <chave>`. Fato: `cmd/dh/main.go:626-647`, `internal/harness/config_set.go:9-23`.
- `dh validate` — interno. Uso: `validate [--source-only] [caminho]`. Manutenção do kit. Fato: `cmd/dh/main.go:135-165`.
- `dh build` — interno. Uso: `build [--targets os/arch,...] [--no-binaries]`. Manutenção do kit. Fato: `cmd/dh/main.go:91-133`.
- `dh snapshot subagents` — interno. Uso: `snapshot subagents`. Chamado pelo Claude Code (`subagentStatusLine`). Fato: `cmd/dh/main.go:67-71`, `adapters/claude-code/plugin/settings.json:4`.

Regras comuns aos públicos:

- Sem subcomando, ou com um desconhecido, o `dh` imprime o uso no stderr e sai com 1. Fato: `cmd/dh/main.go:25-28,60-63`.
- Erro de uso ou de E/S sai com 1. As mensagens de erro vão para o stderr, em pt-BR, e não são contrato.
- Uso completo do `dh memory`: `uso: dh memory hash [--file MEMORY.md|FACTS.md] [pasta-do-projeto] | dh memory write --expect <sha256|absent> [--file MEMORY.md|FACTS.md] [--from <arquivo>] [pasta-do-projeto]`. Fato: `cmd/dh/main.go:172`.
- `harness-path`, `link`, `projects` e `config` aceitam as flags em qualquer posição. `memory` lê as flags antes da pasta. Fato: `cmd/dh/main.go:447-465`, `:178-182`.
- O invólucro `bin/dh` (`bin\dh.cmd` no Windows) sem o binário da plataforma avisa no stderr e sai com 1. Fato: `adapters/claude-code/plugin/bin/dh:21-26`, `adapters/claude-code/plugin/bin/dh.cmd:3-7`.

Saídas por subcomando:

| Subcomando | Saída padrão | Códigos de saída | Fato |
| --- | --- | --- | --- |
| `dh memory hash [--file MEMORY.md ou FACTS.md] [pasta-do-projeto]` | o sha256 do registro, ou `absent` | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:172-201` |
| `dh memory write --expect <sha256 ou absent> [--file MEMORY.md ou FACTS.md] [--from <arquivo>] [pasta-do-projeto]` | `written <sha256>`; o conteúdo novo vem do `--from` ou da entrada padrão | 0 gravou; 1 uso ou E/S; 3 o arquivo mudou desde a leitura, e nada foi gravado | `cmd/dh/main.go:169-170,203-244` |
| `dh facts check [pasta-do-projeto]` | linha 1: `ok <n> fatos <m> candidatos` ou `absent`; linha 2: `sha <curto>` ou `sha ausente` (só quando a linha 1 sai ou há violação; nunca no modo none nem em erro de uso ou E/S) | 0 arquivo bom ou ausente; 1 violação, modo none ou erro | `cmd/dh/main.go:251-296` |
| `dh snapshot prune [--days N]` | `removidos <n>`; padrão de 7 dias | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:72-84,427-439` |
| `dh doctor [pasta]` | relatório em Markdown; a última linha é `status: aprovado` ou `status: reprovado (<motivo>)` | 0 aprovado; 1 reprovado | `internal/doctor/doctor.go:72-77` |
| `dh harness-path [pasta]` | `mode: <repo, global ou none>` e, fora do none, `dir: <caminho>` | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:473-478,510-513` |
| `dh harness-path [pasta] --json` | `{"mode","dir","pdocs","metrics","defaults":{"mode","reviewers","worktree"},"linked_worktree"}`; `metrics` é `<home>/metrics/<nome>` (nome registrado do checkout principal, senão o nome da pasta dele; igual em todo worktree ligado; a pasta não é criada) ou `""` quando o nome do projeto é inválido (sem `<home>` o comando sai com 1, uso ou E/S); `defaults.reviewers` é o bloco YAML cru do `config.yaml` numa string; `defaults.worktree` é o valor efetivo (`on-request` quando ausente); `linked_worktree` é `null` ou `{"main","gitdir","commondir"}` | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:514-535,537-543`, `internal/harness/resolve.go:10-13`, `internal/harness/worktree.go:13-17`, `internal/harness/metrics.go:7-24` |
| `dh link [nome] [--off] [pasta]` | igual ao texto do `harness-path`; com `--json`, `{"mode","dir"}`; o aviso no stderr (saída 0) sai só quando o modo resolvido é `none` com a pasta ligada: `<home>/projects/<nome>/` tem `pdocs/` e nenhum de `project.yaml`, `MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `tasks/`, `prd/`, e `<pasta>/.harness/` não existe; a pasta do projeto vazia, inclusive a que o próprio `dh link` cria, conta como harness (PRD-017 R2): modo `global`, sem aviso | 0 ok; 1 uso, nome em conflito ou E/S | `cmd/dh/main.go:569-583` (aviso em `:579-581`), `internal/harness/pdocs.go:16-27` |
| `dh projects` | uma linha por projeto: `<nome>`, `<modo>`, `<caminho>` e `<harness>` separados por tab; com `--json`, uma lista de `{"name","path","mode","harness"}` (`[]` quando vazia) | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:604-614`, `internal/harness/projects.go:13-18` |
| `dh config` | `mode: <valor>` e `worktree: <valor gravado>`; com `--json`, `{"mode","worktree"}` com o `worktree` efetivo | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:654-662` |
| `dh config set <chave> <valor>` e `dh config unset <chave>` | nada; chaves `mode` (`repo` ou `global`) e `worktree` (`always` ou `on-request`); `reviewers`, `projects` e qualquer outra chave são recusadas com saída 1 (a mensagem não é contrato) | 0 gravou; 1 entrada inválida, e o arquivo não muda | `internal/harness/config_set.go:9-23,39-56` |

## 3. Chaves dos três YAML

Congelam o nome, o tipo e o padrão. Um valor novo numa chave existente, ou uma chave nova opcional, entra numa versão menor.

### `project.yaml` (no harness dir)

| Chave | Tipo e valores | Padrão | Quem lê | Fato |
| --- | --- | --- | --- | --- |
| `profile`, `profile_source` | texto | escrito pelo `/dh:setup` | `project-onboarding`, para comparar num novo setup | `profiles/examples/project.yaml:5-6` |
| `commands.<nome>.value`, `commands.<nome>.source` | texto ou `null`; nomes usuais `test`, `lint`, `build`, `run`, e outros livres | escrito pelo `/dh:setup` | Coordenador, `qa-verifier`, `/dh:plan-loop`, `external-clis` | `profiles/examples/project.yaml:7-19`, `.commands/plan-loop.md:35` |
| `conventions_applied`, `conflicts`, `notes` | listas de texto | escrito pelo `/dh:setup` | `project-onboarding` | `profiles/examples/project.yaml:20-25` |
| `review_guide` | caminho relativo ao repositório, sem `..` | `REVIEW.md`, escrito pelo `/dh:setup` | Coordenador (caminho crítico), `qa-verifier`, `reviewer` | `.skills/project-onboarding/SKILL.md:67`, `.agents/reviewer.md:81`, `profiles/examples/project.yaml:36` |
| `reviewers.code`, `reviewers.document`, `reviewers.security` | lista de `claude`, `"cli:<binário>/<slug>"` ou `{reviewer: "cli:<binário>/<slug>", timeout_minutes: <n>}` | ausente: só Claude | Coordenador, `external-clis`, `/dh:plan-loop` | `.skills/external-clis/references/coordenador.md:5` |
| `plan_loop.wave_cap`, `plan_loop.dispatch_cap` | inteiros | 6 e 48 | `/dh:plan-loop` | `.commands/plan-loop.md:27-28`, `profiles/examples/project.yaml:37-40` |
| `triage` | `on` ou `off` | `on` | Coordenador e o mod do Claude Code; `off` manda todo pedido de implementação ao fluxo completo | `profiles/examples/project.yaml:41-43` |

Legado: `language` e a antiga chave de idioma do código dentro de `conventions` (removida na 0.69.0) são lidas, ignoradas e avisadas pelo `dh doctor`, sem mudar o exit (`internal/harness/project.go:15-17,52-55`, `internal/doctor/harness.go:92-121`).

Idioma: não há chave de idioma. Commits, PRs, código, comentários e docstrings do projeto são sempre em inglês, sem exceção; um `AGENTS.md`, `CLAUDE.md` ou `README.md` do projeto não muda isso. README, `docs/` e os outros documentos do projeto ficam no idioma que as partes combinarem; a conversa com o operador e os registros do kit são em pt-BR (ADR-011, emenda de 2026-12-05; `.agents/coordinator.md:86`).

### `local.yaml` (no harness dir, só desta máquina)

| Chave | Tipo e valores | Padrão | Quem lê | Fato |
| --- | --- | --- | --- | --- |
| `worktree` | `always` ou `on-request`, linha de topo lida como texto | ausente: `defaults.worktree` do `dh harness-path --json` | Coordenador (`/dh:build`, `/dh:auto`) | `.commands/build.md:33`, `.skills/external-clis/references/local.yaml.example:9-13` |
| `binaries.<cli>` | caminho: comando no PATH, `~/…` ou relativo ao projeto | ausente: só `command -v` | `external-clis` | `.skills/external-clis/references/local.yaml.example:15-19` |
| `models.<cli>` | lista de slugs medidos nesta máquina | ausente: a CLI não roda | `external-clis` | `.skills/external-clis/references/local.yaml.example:21-26` |

### `config.yaml` (em `<home>`)

| Chave | Tipo e valores | Padrão | Quem lê | Fato |
| --- | --- | --- | --- | --- |
| `mode` | `repo` ou `global` | ausente: o `/dh:setup` pergunta | `dh`, `/dh:setup` | `internal/harness/config.go:193-210`, `internal/harness/config_set.go:9` |
| `worktree` | `always` ou `on-request` | ausente: `on-request` | `dh`, Coordenador | `internal/harness/config.go:193`, `cmd/dh/main.go:536-542` |
| `reviewers` | bloco YAML com a forma de `reviewers` do `project.yaml` | ausente: o setup não copia nada | `dh harness-path --json`, `/dh:setup` (copia para o `project.yaml` novo) | `internal/harness/config.go:211-215`, `internal/harness/config_set.go:16-17` |
| `projects` | mapa `"<caminho>": <nome>` | vazio | `dh` | `internal/harness/config.go:216`, `internal/harness/config_set.go:18-19` |

Legado: `dashboard` e `language` são lidas, ignoradas e preservadas ao salvar; `dh config` e `dh doctor` avisam (`cmd/dh/main.go:617-624`).

## 4. Layout da pasta do harness

Congelam os nomes de topo. O conteúdo e os ids dentro de `tasks/` e de `sessions/` ficam livres.

`<home>` é `$DH_HOME`; senão `$HOME/.harness`; senão `$USERPROFILE/.harness`; senão `<UserHomeDir>/.harness`, a pasta pessoal que o sistema informa (`internal/harness/home.go:16-35`; o último em `:31-33`).

| Caminho | O que é | Fato |
| --- | --- | --- |
| `<home>/config.yaml` | registro de projetos e padrões; só o `dh` escreve | `internal/harness/home.go:80` |
| `<home>/projects/<nome>/` | harness dir no modo global | `internal/harness/home.go:59-75` |
| `<home>/projects/<nome>/pdocs/` | documentação do projeto, nos dois modos | `internal/harness/pdocs.go:9-14` |
| `<home>/sessions/<session-id>.json` | instantâneo de sessão gravado pelo mod; conteúdo livre | `internal/harness/home.go:38` |
| `<home>/metrics/<nome>/TRIAGE.md` | registro das decisões de triagem, uma linha por pedido; só o Coordenador escreve; não é harness dir | `internal/harness/metrics.go:7-24` |
| `<repo>/.harness/` | harness dir no modo repo; vence o modo global | `docs/adr/ADR-007-harness-global.md`, `AGENTS.md:21` |

Dentro do harness dir, os nomes de topo: `project.yaml`, `local.yaml`, `MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `FACTS.md`, `REPO-MAP.md`, `tasks/`, `prd/`, `adr/`, `rfc/` e `proposals/`. Um destes marca a pasta como harness dir: `project.yaml`, `MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `tasks`, `prd` (`internal/harness/pdocs.go:22`).

Na árvore do projeto: `REVIEW.md` na raiz (o guia de revisão, quando o `review_guide` aponta para ele; `.skills/project-onboarding/SKILL.md:67`) e `.worktrees/<id>/`, ignorado pelo git (`.commands/setup.md:20,45`, `.commands/build.md:35-36`).

## 5. Fora do contrato

- Agentes, skills, templates e o texto dos comandos.
- Os comandos experimentais (`/dh:plan-loop`, `/dh:dream`, `/dh:improve`) e os subcomandos internos (`dh validate`, `dh build`, `dh snapshot subagents`).
- Os ids e o conteúdo de `tasks/` e de `sessions/`.
- Os adapters `generic` e `antigravity` (e o layout `dist/antigravity/`), que são experimentais (ADR-019). Só o adapter `claude-code` é estável.
- As mensagens de erro e o corpo do relatório do `dh doctor`, menos a linha `status:`.

## 6. Dívida registrada, fora do contrato

- `subagentStatusLine`: a CLI 2.1.337 marca o campo como obsoleto em favor dos mods ("subagentStatusLine is deprecated in favor of mods and will stop working in a future release"). Ele alimenta o `dh snapshot subagents`, que é interno. Quando a CLI deixar de chamá-lo, o subcomando e a linha do `settings.json` saem numa versão menor, sem quebra de contrato. Fato: `adapters/claude-code/plugin/settings.json:2-4`.
