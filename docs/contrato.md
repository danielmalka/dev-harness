# Contrato da 1.0 · superfície congelada

Esta é a lista exata do que congelou na 1.0.0 ([ADR-017](adr/ADR-017-contrato-1.0.md)). O que está aqui só muda com quebra numa versão maior (3.0). O que não está aqui é livre: agentes, skills, texto interno, mensagens de erro e o que for marcado como experimental ou interno.

Cada item traz o fato (arquivo:linha) de onde vem. Base histórica do levantamento da superfície: 0.65.0, versão em que o contrato foi redigido.

O teste `internal/kit/contrato_test.go` confere as seções 1 e 2 contra `.commands/` e contra o `usage()` do `dh` (`cmd/dh/main.go`). Quebra o teste: um arquivo novo, removido ou renomeado em `.commands/`; uma marca experimental além dos três comandos e dos subcomandos `dh triagem` e `dh decidir`; um subcomando novo, removido ou renomeado no `usage()`; e qualquer mudança no texto de uso de um subcomando no `usage()` ou no uso completo do `dh memory` (`memUsage`, com `--file`, `--expect` e `--from`) ou do `dh pacote-cego` (`pcUsage`) ou do `dh triagem` (`triagemUsage`) ou do `dh decidir` (`decidirUsage`). O teste não confere saídas, tokens, códigos de saída, campos do JSON nem chaves dos YAML. As linhas que começam com `- \`/dh:`, `- \`dh ` e `- Uso completo do` têm forma fixa, porque o teste as lê.

## 1. Comandos `/dh:*`

Estável congela o nome e as formas de argumento citadas. Experimental pode mudar ou sair numa versão menor. Os comandos marcados "manual" têm `disable-model-invocation: true`: só o dono os dispara.

- `/dh:auto` — estável. Encadeia discover, plan, build, secure, review e release. Fato: `.commands/auto.md:3`.
- `/dh:build` — estável. Implementa uma fatia com QA e revisão. Fato: `.commands/build.md:3`.
- `/dh:consolidate-memory` — estável. Manual. Arquiva o `MEMORY.md` no `EPOCHAL.md`. Fato: `.commands/consolidate-memory.md:3,10`.
- `/dh:discover` — estável. Pedido vago vira resumo com aceite. Fato: `.commands/discover.md:3`.
- `/dh:doctor` — estável. Diagnóstico do kit, do runtime e do projeto. Fato: `.commands/doctor.md:3`.
- `/dh:document` — estável. Docs de uso e operação, e os pdocs. Precisa de Bash e Python 3. Fato: `.commands/document.md:3`.
- `/dh:dream` — experimental. Manual. Propõe checagens para achados repetidos; grava propostas, sem uso medido. Fato: `.commands/dream.md:3,10`.
- `/dh:fix` — estável. Reproduz, diagnostica e corrige com evidência. Fato: `.commands/fix.md:3`.
- `/dh:handoff` — estável. Estado para a próxima sessão. Fato: `.commands/handoff.md:3`.
- `/dh:improve` — experimental. Manual. Melhora o próprio kit; só serve num checkout do kit. Fato: `.commands/improve.md:3,9,10`.
- `/dh:plan` — estável. Divide o trabalho em fatias, com a página de aprovação nos pdocs (Bash e Python 3). Fato: `.commands/plan.md:3`.
- `/dh:plan-loop` — experimental. Planos concorrentes em ondas com CLIs externas; depende de CLIs de terceiros. Fato: `.commands/plan-loop.md:3`.
- `/dh:refactor` — estável. Muda a estrutura provando o comportamento. Fato: `.commands/refactor.md:3`.
- `/dh:release` — estável. Manual. Pacote de prontidão de release, sem ação remota. Fato: `.commands/release.md:3,10`.
- `/dh:resume` — estável. Reconcilia o handoff com a árvore. Fato: `.commands/resume.md:3`.
- `/dh:review` — estável. Revisão de correção e especificação. Fato: `.commands/review.md:3`.
- `/dh:secure` — estável. Revisão de segurança, só leitura. Fato: `.commands/secure.md:3`.
- `/dh:setup` — estável. Manual. Perfil do projeto e registros. Fato: `.commands/setup.md:3,10`.
- `/dh:understand` — estável. Mapeia o código de uma pergunta, só leitura. Fato: `.commands/understand.md:3`.
- `/dh:verify` — estável. Checagens de aceite em matriz. Fato: `.commands/verify.md:3`.

Formas de argumento congeladas:

- `/dh:review pr <n>`: `pr` só como primeiro token exato, seguido de dígitos. Fato: `.commands/review.md:5,17`.
- `/dh:review feature PRD-<n>`: o argumento inteiro é exatamente `feature PRD-<dígitos>`. Fato: `.commands/review.md:19`.
- `/dh:setup bootstrap`. Fato: `.commands/setup.md:3,28`.

O resto do texto de argumento de cada comando (`argument-hint`) é orientação, não contrato.

## 2. Subcomandos do `dh`

Público congela o nome, as flags do uso, os códigos de saída, os tokens e os campos do `--json`. Interno pode mudar ou sair numa versão menor. O uso abaixo é o trecho exato do `usage()` (`cmd/dh/main.go`, `usage()`); os públicos vêm antes de `; internos:` e os experimentais depois, em `; experimentais:`. Experimental (ADR-017) é ainda mais livre que interno: nasce fora do congelamento e pode mudar de flags, saída e nome numa versão menor; só o CHANGELOG avisa.

- `dh memory` — público. Uso: `memory <hash|write>`. Fato: `cmd/dh/main.go:183-265`.
- `dh facts check` — público. Uso: `facts check [pasta-do-projeto]`. Fato: `cmd/dh/main.go:267-312`.
- `dh pacote-cego` — público. Uso: `pacote-cego <iniciar|fechar|diff|conferir|limpar|guardar-pedido|limpar-sessao>`. Pacote da conferência cega (cartão 440), camada portátil: funciona sem o mod. Fato: `cmd/dh/pacote_cego.go:15-104`, `internal/blindpack/blindpack.go`.
- `dh snapshot prune` — público. Uso: `snapshot prune [--days N]`. Fato: `cmd/dh/main.go:88-100,443-455`.
- `dh version` — público. Uso: `version`. Fato: `cmd/dh/main.go` (desde a 2.3.0).
- `dh doctor` — público. Uso: `doctor [pasta-do-plugin-ou-raiz-do-kit]`. Fato: `cmd/dh/main.go:32-41`, `internal/doctor/doctor.go:20-74`.
- `dh harness-path` — público. Uso: `harness-path [pasta] [--json]`. Fato: `cmd/dh/main.go:496-549`.
- `dh link` — público. Uso: `link [nome] [--off] [pasta] [--json]`. Fato: `cmd/dh/main.go:572-611`.
- `dh projects` — público. Uso: `projects [--json]`. Fato: `cmd/dh/main.go:613-643`.
- `dh config` — público. Uso: `config [--json]`. Fato: `cmd/dh/main.go:654-696`.
- `dh config set` — público. Uso: `config set <chave> <valor>`. Fato: `cmd/dh/main.go:654-674`, `internal/harness/config_set.go:9-45`.
- `dh config unset` — público. Uso: `config unset <chave>`. Fato: `cmd/dh/main.go:654-674`, `internal/harness/config_set.go:9-45`.
- `dh abrir` — público. Uso: `abrir <cli> <perfil> [instrução] [--worktree <nome>] [--model <nome>]`. Fato: `cmd/dh/abrir.go` (desde a 2.0.0). Abre uma sessão interativa na pasta atual com o texto do perfil, mais a instrução, como um único argumento: no terminal, ou numa janela nova quando `$TMUX` não está vazio. CLIs: `claude`, `codex` e `mcode` (prompt posicional), `agy` (`-i`) e `opencode` (`--prompt`). Perfis: `<home>/perfis/<nome>.md` vence o do kit (`coordenador`, `pm`, `dev`, `verificador`, `tester`); o texto dos perfis não é contrato. Não passa flag de permissão nem de modo não interativo. Com `--worktree <nome>` ou `--worktree=<nome>` (`^[A-Za-z0-9][A-Za-z0-9_-]*$`, só dentro de um repositório git), abre em `.worktrees/<nome>` do checkout principal; se não existe, num terminal interativo lista as existentes e pergunta se cria `.worktrees/<nome>` (`[s/N]`); com `s`, cria a worktree numa branch `<nome>` a partir do HEAD da pasta atual. Nunca remove worktree. Desde a 2.1.0: a pergunta diz a branch (ou o commit, com HEAD destacado) de origem (o texto da pergunta não é contrato); pasta existente em `.worktrees/<nome>` que o git não lista como worktree é recusada. `--model <nome>` ou `--model=<nome>` passa o modelo à sessão aberta pela flag `--model` de `claude`, `codex`, `agy` e `mcode` (não muda o modelo de subagentes); `opencode` é recusado, porque a interface interativa dele não tem essa flag. `--help` e `-h` mostram o uso, saem com 0 e não abrem nada. Outro argumento iniciado por `-` (inclusive uma instrução), opção sem valor ou repetida sai com 1 e não abre nada.
- `dh validate` — interno. Uso: `validate [--source-only] [caminho]`. Manutenção do kit. Fato: `cmd/dh/main.go:151-181`.
- `dh build` — interno. Uso: `build [--targets os/arch,...] [--no-binaries]`. Manutenção do kit. Fato: `cmd/dh/main.go:107-149`.
- `dh triagem` — experimental. Uso: `triagem <antes|depois|fim>`. As três chamadas do caminho curto do nível simples (PRD-037, tarefa C): `antes` grava a linha inicial do `TRIAGE.md` e inicia o pacote cego; `depois` fecha o pacote e imprime arquivos e linhas, vetos V1 a V4 e V8, V5 lido da base, o resultado de cada comando de gate e `dispensa do qa-verifier: sim (selo provado)` ou `não (<motivos>)`, com o veredito `veredito.txt` no pacote quando sim (ADR-022); com `--pr <base>` ou `--sinais <base>` só lê o diff (`base...HEAD` ou a árvore), sem pacote nem gate; `fim` grava a linha final (12 colunas, subida `—` sem subida; resultado `provado` só com o veredito do pacote) e limpa o pacote. Só a sessão principal o roda (o mod nega a subagente). No Windows, um gate com `;` fora de aspas duplas é recusado sem executar nada (o `cmd` não separa comandos por `;`): o resultado do gate é falha, com a mensagem que sugere `&&`; em Linux e macOS o `;` segue como antes (2.2.0). Fato: `cmd/dh/triagem.go`, `cmd/dh/triagem_diff.go`.
- `dh decidir` — experimental. Uso: `decidir [--validar] <perguntas.json> [<respostas.json>, só com --validar] [--espera <duração>] [--sem-navegador] [--respostas <arquivo|->] [--gravar]`. Confere o `perguntas.json` (schema v1, limites em caracteres: `tema` 80, `titulo` e `rotulo` 200, `contexto`, `descricao` e `recomendacao` 2000, `texto` de resposta 10 000, 1 a 50 itens, `id` de até 40, arquivo até 1 MiB: `versao`, `tema`, `itens` com `id`, `titulo`, `tipo`, `obrigatoria` e, em `escolha` e `multipla`, de 2 a 10 `opcoes`) e, se vier, o `respostas.json` contra as perguntas (`decisao` vale `ok`, `ajustar`, `rejeitar`, `escolhida`, `texto` ou `pulada`). Com `--validar` imprime `ok` e sai com 0, ou lista cada violação com o caminho do campo no stderr e sai com 1. Sem `--validar` sobe um servidor só em `127.0.0.1`, numa porta livre, imprime a URL no stderr, tenta abrir o navegador e espera o dono; o stdout recebe só o `respostas.json` validado (JSON indentado, uma vez). Saídas: 0 o dono enviou; 1 uso, entrada inválida ou E/S; 2 o dono cancelou (Cancelar, aba fechada ou Ctrl-C) sem enviar; 3 o tempo de `--espera <duração>` acabou (sem ela, espera sem limite). Os códigos não mudam entre minors. Com `--sem-navegador` (desde a 1.14.0) o `dh` não tenta abrir o navegador, só imprime a URL no stderr e segue servindo em `127.0.0.1` (para túnel, `ssh -L`, ou para abrir à mão); nenhuma flag escolhe outro host; `--validar` recusa `--sem-navegador`, `--respostas` e `--gravar` (uso, saída 1). Com `--respostas <arquivo|->` não sobe servidor: confere o arquivo (ou o stdin, com `-`) como `respostas.json` das perguntas dadas, imprime no stdout o mesmo JSON indentado e sai com 0, ou lista as violações no stderr e sai com 1; não combina com `--validar`, `--sem-navegador` nem `--espera`. Com `--gravar` grava a cópia exata do stdout em `docs/decisoes/<AAAA-MM-DD>-<slug do tema>.json` na raiz do repositório git da pasta atual (cria a pasta; se o arquivo existe, grava `-2`, `-3` sem sobrescrever); fora de um repositório git falha com 1 antes de subir o servidor ou ler `--respostas`; nunca grava no harness dir, recusa (saída 1, nada gravado) uma pasta `docs/` ou `docs/decisoes` que seja link simbólico para fora do repositório, e sem `--gravar` nada é criado; vale com o servidor e com `--respostas`, não com `--validar`. Fato: `cmd/dh/decidir.go`, `cmd/dh/decidir_serve.go`, `internal/decidir/gravar.go`, `internal/decidir/server.go`, `internal/decidir/validate.go`.
- `dh snapshot subagents` — interno. Uso: `snapshot subagents`. O Claude Code não o chama mais desde a 2.1.323 (removeu a `subagentStatusLine`); fica por contrato, sem chamador. Fato: `cmd/dh/main.go:83-87`.

Regras comuns aos públicos:

- Sem subcomando, ou com um desconhecido, o `dh` imprime o uso no stderr e sai com 1. Fato: `cmd/dh/main.go:25-28,76-79`.
- Erro de uso ou de E/S sai com 1. As mensagens de erro vão para o stderr, em pt-BR, e não são contrato.
- Uso completo do `dh memory`: `uso: dh memory hash [--file MEMORY.md|FACTS.md] [pasta-do-projeto] | dh memory write --expect <sha256|absent> [--file MEMORY.md|FACTS.md] [--from <arquivo>] [pasta-do-projeto]`. Fato: `cmd/dh/main.go:188`.
- Uso completo do `dh triagem`: `uso: dh triagem antes --id <tarefa> --base <ref> [--criterio <arquivo>] [--forcado <nível>] [--nivel <nível>] (--pedido-arquivo <arquivo>... | --pedido-stdin) | dh triagem depois (<dir> [--id <tarefa>] | [<dir>] --pr <base> | --sinais <base>) | dh triagem fim <dir> --id <tarefa> --nivel-final <nível> --resultado <valor> [--subida <texto>]`. `--forcado` vence `--nivel` (proposto = forçado, coluna forçado `sim`). As flags valem em qualquer posição; rodam no repo da pasta atual. Fato: `cmd/dh/triagem.go`.
- Uso completo do `dh decidir`: `uso: dh decidir [--validar] <perguntas.json> [<respostas.json>, só com --validar] [--espera <duração>] [--sem-navegador] [--respostas <arquivo|->] [--gravar]`. Fato: `cmd/dh/decidir.go`.
- Uso completo do `dh pacote-cego`: `uso: dh pacote-cego iniciar --base <ref> (--pedido-arquivo <arquivo>... | --pedido-stdin) [--criterio <arquivo>] [--pasta <dir>] | dh pacote-cego fechar <dir> | dh pacote-cego diff <base> | dh pacote-cego conferir <dir> --manifest <sha256> | dh pacote-cego limpar <dir> | dh pacote-cego guardar-pedido --pasta <dir> | dh pacote-cego limpar-sessao <dir>`. As flags valem em qualquer posição; todos rodam no repo da pasta atual. Fato: `cmd/dh/pacote_cego.go:15`.
- `harness-path`, `link`, `projects` e `config` aceitam as flags em qualquer posição. `memory` lê as flags antes da pasta. Fato: `cmd/dh/main.go:463-481`, `:195-203,220-230`.
- O invólucro `bin/dh` (`bin\dh.cmd` no Windows) sem o binário da plataforma avisa no stderr e sai com 1. Fato: `adapters/claude-code/plugin/bin/dh:21-26`, `adapters/claude-code/plugin/bin/dh.cmd:3-7`.

Saídas por subcomando:

| Subcomando | Saída padrão | Códigos de saída | Fato |
| --- | --- | --- | --- |
| `dh memory hash [--file MEMORY.md ou FACTS.md] [pasta-do-projeto]` | o sha256 do registro, ou `absent` | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:188-218` |
| `dh memory write --expect <sha256 ou absent> [--file MEMORY.md ou FACTS.md] [--from <arquivo>] [pasta-do-projeto]` | `written <sha256>`; o conteúdo novo vem do `--from` ou da entrada padrão | 0 gravou; 1 uso ou E/S; 3 o arquivo mudou desde a leitura, e nada foi gravado | `cmd/dh/main.go:185-186,219-260` |
| `dh facts check [pasta-do-projeto]` | linha 1: `ok <n> fatos <m> candidatos` ou `absent`; linha 2: `sha <curto>` ou `sha ausente` (só quando a linha 1 sai ou há violação; nunca no modo none nem em erro de uso ou E/S) | 0 arquivo bom ou ausente; 1 violação, modo none ou erro | `cmd/dh/main.go:267-312` |
| `dh snapshot prune [--days N]` | `removidos <n>`; padrão de 7 dias | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:88-100,443-455` |
| `dh pacote-cego iniciar --base <ref> (--pedido-arquivo <arquivo>... ou --pedido-stdin) [--criterio <arquivo>] [--pasta <dir>]` | o caminho absoluto do pacote novo, `<pasta>/pacote-<id>` (padrão da pasta: `dh-pacote-cego` na pasta temporária do sistema; modo 700; nunca dentro do repo). Grava `pedido.md` (as partes na ordem, separadas pela linha `--- dh pacote-cego: parte seguinte ---`), `pedido.shas`, `pedido.origem` (`mod` com `--pedido-arquivo`, `declarada` com `--pedido-stdin`), `base.txt` (`ref:` e `sha:`), `criterio.md` (opcional) e `ANTES.sha256`, com a cópia deste em `$(git rev-parse --git-common-dir)/dh-pacote-cego/<id>/`; apaga pacotes e cópias com mais de 24 h | 0 ok; 1 uso, base inválida, parte vazia ou com a linha separadora, ou E/S | `cmd/dh/pacote_cego.go:106-150`, `internal/blindpack/blindpack.go:166-255` |
| `dh pacote-cego fechar <dir>` | linha 1: o sha256 do `MANIFEST.sha256`; linha 2: `sinais: <n> arquivos, <m> linhas`. Grava `diff.patch` e `MANIFEST.sha256` (de novo no mesmo pacote numa segunda passagem) | 0 ok; 1 uso, não é pacote, git ou E/S | `cmd/dh/pacote_cego.go:51-58`, `internal/blindpack/blindpack.go:299-326` |
| `dh pacote-cego diff <base>` | o diff único do pacote: `git diff-index -p --no-renames <base>` e, para cada arquivo não rastreado e não ignorado em ordem alfabética, `git diff --no-index /dev/null <arquivo>`; nunca escreve no índice | 0 ok; 1 uso ou git | `internal/blindpack/blindpack.go:89-125` |
| `dh pacote-cego conferir <dir> --manifest <sha256>` | `confere`, `origem: <mod ou declarada>` e `dh: <versão> sha256:<sha do binário>`; na falha, nada no stdout e `não confere: <motivo>` no stderr | 0 confere; 1 qualquer erro: uso, MANIFEST, arquivo fora do MANIFEST ou que não bate, `ANTES.sha256` diferente da cópia, `pedido.md` que não é a concatenação das partes, `diff.patch` diferente do diff de agora, git ou E/S | `cmd/dh/pacote_cego.go:67-74`, `internal/blindpack/blindpack.go:383-481` |
| `dh pacote-cego limpar <dir>` | `removidos <n>`: o pacote e a cópia do `ANTES` | 0 ok; 1 uso, pasta que não é pacote, git ou E/S | `cmd/dh/pacote_cego.go:75-82`, `internal/blindpack/blindpack.go:483-507` |
| `dh pacote-cego guardar-pedido --pasta <dir>` | linha 1: o caminho do arquivo novo `<dir>/pedido-<id>.md` (modo 600) com o stdin; linha 2: o sha256 dele. Uso do mod do Claude Code (`prompt.submit`): `<dir>` é a pasta privada da sessão, com prefixo `sessao-`; o `dh` a cria com modo 700 e uma marca `.dh-sessao` quando falta (e então apaga as pastas de sessão vizinhas com mais de 24 h, como o `limpar-sessao`), e recusa uma pasta existente sem a marca | 0 ok; 1 uso, pedido vazio ou com a linha separadora, nome sem o prefixo, pasta sem a marca, pasta dentro do repo, git ou E/S | `cmd/dh/pacote_cego.go:83-93`, `internal/blindpack/session.go:42-91` |
| `dh pacote-cego limpar-sessao <dir>` | `removidos <n>`: a pasta da sessão (pedidos e pacotes) e as pastas de sessão vizinhas com mais de 24 h; só pastas com o prefixo `sessao-` e a marca `.dh-sessao`. Pasta já ausente não é erro | 0 ok; 1 uso, nome sem o prefixo, pasta sem a marca ou E/S | `cmd/dh/pacote_cego.go:94-100`, `internal/blindpack/session.go:93-131` |
| `dh abrir <cli> <perfil> [instrução] [--worktree <nome>]` | a da CLI (fora do tmux, herda o terminal); dentro do tmux, nada | fora do tmux, o código da CLI (1 se ela morrer por sinal); dentro do tmux, o do `tmux new-window`; 1 uso, CLI ou perfil desconhecido (o erro lista os válidos), CLI ausente do PATH, CLI que é script `.cmd`/`.bat`, nome de worktree inválido, pasta fora de repositório git, worktree não criada (resposta diferente de `s`, sem terminal interativo, ou erro do git, repassado), ou E/S; nesses casos nada é aberto | `cmd/dh/abrir.go` |
| `dh version` | a versão do kit com que o `dh` foi compilado, numa linha (ex.: `2.3.0`) | 0 ok; 1 argumento a mais (uso no stderr, stdout vazio) | `cmd/dh/main.go` |
| `dh doctor [pasta]` | relatório em Markdown; a última linha é `status: aprovado` ou `status: reprovado (<motivo>)` | 0 aprovado; 1 reprovado | `internal/doctor/doctor.go:68-73` |
| `dh harness-path [pasta]` | `mode: <repo, global ou none>` e, fora do none, `dir: <caminho>` | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:489-494,526-529` |
| `dh harness-path [pasta] --json` | `{"mode","dir","pdocs","global","metrics","defaults":{"mode","reviewers","worktree"},"linked_worktree"}`; `global` é `<home>/projects/<nome>` (nome registrado do checkout principal, igual em todo worktree ligado; nos modos `repo` e `global`; no modo `global` é igual a `dir`; `""` no modo `none` ou com nome inválido; a pasta não é criada; desde a 1.17.0, PRD-040); `metrics` é `<home>/metrics/<nome>` (nome registrado do checkout principal, senão o nome da pasta dele; igual em todo worktree ligado; a pasta não é criada) ou `""` quando o nome do projeto é inválido (sem `<home>` o comando sai com 1, uso ou E/S); `defaults.reviewers` é o bloco YAML cru do `config.yaml` numa string; `defaults.worktree` é o valor efetivo (`on-request` quando ausente); `linked_worktree` é `null` ou `{"main","gitdir","commondir"}` | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:530-549,551-562`, `internal/harness/global.go:7-12`, `internal/harness/resolve.go:10-13`, `internal/harness/worktree.go:13-17`, `internal/harness/metrics.go:7-24` |
| `dh link [nome] [--off] [pasta]` | igual ao texto do `harness-path`; com `--json`, `{"mode","dir"}`; o aviso no stderr (saída 0) sai só quando o modo resolvido é `none` com a pasta ligada: `<home>/projects/<nome>/` tem só dado sempre global (`pdocs/`, `mocks/` ou `local.yaml`) e nenhum de `project.yaml`, `MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `tasks/`, `prd/`, e `<pasta>/.harness/` não existe; a pasta do projeto vazia, inclusive a que o próprio `dh link` cria, conta como harness (PRD-017 R2): modo `global`, sem aviso; o aviso de falta de marcador continua valendo para a pasta só com dado sempre global (PRD-017 R2; o PRD-040 não o muda) | 0 ok; 1 uso, nome em conflito ou E/S | `cmd/dh/main.go:597-611` (aviso em `:607-609`), `internal/harness/pdocs.go:17-33` |
| `dh projects` | uma linha por projeto: `<nome>`, `<modo>`, `<caminho>` e `<harness>` separados por tab; com `--json`, uma lista de `{"name","path","mode","harness"}` (`[]` quando vazia) | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:628-642`, `internal/harness/projects.go:13-18` |
| `dh config` | `mode: <valor>`, `worktree: <valor gravado>` e `ai_mention_guard: <efetivo>`; com `--json`, `{"mode","worktree","ai_mention_guard"}` com o `worktree` e o `ai_mention_guard` efetivos | 0 ok; 1 uso ou E/S | `cmd/dh/main.go:676-696` |
| `dh config set <chave> <valor>` e `dh config unset <chave>` | nada; chaves `mode` (`repo` ou `global`), `worktree` (`always` ou `on-request`) e `ai_mention_guard` (`on` ou `off`); `reviewers`, `projects` e qualquer outra chave são recusadas com saída 1 (a mensagem não é contrato) | 0 gravou; 1 entrada inválida, e o arquivo não muda | `internal/harness/config_set.go:9-23,25-59` |

## 3. Chaves dos três YAML

Congelam o nome, o tipo e o padrão. Um valor novo numa chave existente, ou uma chave nova opcional, entra numa versão menor.

### `project.yaml` (no harness dir)

| Chave | Tipo e valores | Padrão | Quem lê | Fato |
| --- | --- | --- | --- | --- |
| `profile`, `profile_source` | texto | escrito pelo `/dh:setup` | `project-onboarding`, para comparar num novo setup | `profiles/examples/project.yaml:5-6` |
| `commands.<nome>.value`, `commands.<nome>.source` | texto ou `null`; nomes usuais `test`, `lint`, `build`, `run`, e outros livres | escrito pelo `/dh:setup` | Coordenador, `qa-verifier`, `external-clis` | `profiles/examples/project.yaml:7-19`, `.agents/coordinator.md:101-104` |
| `conventions_applied`, `conflicts`, `notes` | listas de texto | escrito pelo `/dh:setup` | `project-onboarding` | `profiles/examples/project.yaml:20-25` |
| `review_guide` | caminho relativo ao repositório, sem `..` | `REVIEW.md`, escrito pelo `/dh:setup` | Coordenador (caminho crítico), `qa-verifier`, `reviewer` | `.skills/project-onboarding/SKILL.md:67`, `.agents/reviewer.md:81`, `profiles/examples/project.yaml:36` |
| `reviewers.code`, `reviewers.document`, `reviewers.security` | lista de `claude`, `"cli:<binário>/<slug>"` ou `{reviewer: "cli:<binário>/<slug>", timeout_minutes: <n>}` | ausente: só Claude | Coordenador, `external-clis`, `/dh:plan-loop` | `.skills/external-clis/references/coordenador.md:5` |
| `plan_loop.wave_cap`, `plan_loop.dispatch_cap` | inteiros | 6 e 48 | `/dh:plan-loop` | `.commands/plan-loop.md:27-28`, `profiles/examples/project.yaml:37-40` |
| `triage` | `on` ou `off` | `on` | Coordenador e o mod do Claude Code; `off` manda todo pedido de implementação ao fluxo completo | `profiles/examples/project.yaml:41-43` |

Legado: `language` e a antiga chave de idioma do código dentro de `conventions` (removida na 0.69.0) são lidas, ignoradas e avisadas pelo `dh doctor`, sem mudar o exit (`internal/harness/project.go:15-17,52-55`, `internal/doctor/harness.go:92-121`).

Idioma: não há chave de idioma. Commits, PRs, código, comentários e docstrings do projeto são sempre em inglês, sem exceção; um `AGENTS.md`, `CLAUDE.md` ou `README.md` do projeto não muda isso. README, `docs/` e os outros documentos do projeto ficam no idioma que as partes combinarem; a conversa com o operador e os registros do kit são em pt-BR (ADR-011, emenda de 2026-12-05; `.agents/coordinator.md:86`).

### `local.yaml` (na pasta global do projeto, só desta máquina)

Caminho: `<global>/local.yaml`, com `<global>` do campo `global` de `dh harness-path --json`. Recuo (1.19.0): sem ele, o Coordenador lê `<harness dir>/local.yaml` e avisa uma vez; a cópia é dele, por `cp` sem sobrescrever e `cmp`, e a origem fica. O `dh` não lê o arquivo (subcomando nenhum o cria nem o copia).

| Chave | Tipo e valores | Padrão | Quem lê | Fato |
| --- | --- | --- | --- | --- |
| `worktree` | `always` ou `on-request`, linha de topo lida como texto | ausente: `defaults.worktree` do `dh harness-path --json` | Coordenador (`/dh:build`, `/dh:auto`) | `.commands/build.md:33`, `.skills/external-clis/references/local.yaml.example:9-13` |
| `binaries.<cli>` | caminho: comando no PATH, `~/…` ou relativo ao projeto | ausente: só `command -v` | `external-clis` | `.skills/external-clis/references/local.yaml.example:15-19` |
| `models.<cli>` | lista de slugs medidos nesta máquina | ausente: a CLI não roda | `external-clis` | `.skills/external-clis/references/local.yaml.example:21-26` |
| `media_tools` | linha de topo `media_tools:` e itens `- hyperframes` e `- remotion` (lista fechada), lida como texto, sem analisador; o `dh` não a lê (1.21.0) | ausente: nenhuma | Coordenador (`/dh:setup` grava; `/dh:doctor` e `/dh:discover` leem) | `.commands/setup.md`, `.skills/external-clis/references/local.yaml.example:28-34` |

### `config.yaml` (em `<home>`)

| Chave | Tipo e valores | Padrão | Quem lê | Fato |
| --- | --- | --- | --- | --- |
| `mode` | `repo` ou `global` | ausente: o `/dh:setup` pergunta | `dh`, `/dh:setup` | `internal/harness/config.go:193-210`, `internal/harness/config_set.go:9` |
| `worktree` | `always` ou `on-request` | ausente: `on-request` | `dh`, Coordenador | `internal/harness/config.go:193`, `cmd/dh/main.go:564-569` |
| `ai_mention_guard` | `on` ou `off` (2.2.0) | ausente: `off` | `dh`, o mod do Claude Code (nega commit e PR com menção a IA só com `on`) | `internal/harness/config_set.go`, `adapters/claude-code/plugin/hooks/panel.ts` |
| `reviewers` | bloco YAML com a forma de `reviewers` do `project.yaml` | ausente: o setup não copia nada | `dh harness-path --json`, `/dh:setup` (copia para o `project.yaml` novo) | `internal/harness/config.go:211-215`, `internal/harness/config_set.go:16-17` |
| `projects` | mapa `"<caminho>": <nome>` | vazio | `dh` | `internal/harness/config.go:216`, `internal/harness/config_set.go:18-19` |

Legado: `dashboard` e `language` são lidas, ignoradas e preservadas ao salvar; `dh config` e `dh doctor` avisam (`cmd/dh/main.go:645-652`).

## 4. Layout da pasta do harness

Congelam os nomes de topo. O conteúdo e os ids dentro de `tasks/` e de `sessions/` ficam livres.

`<home>` é `$DH_HOME`; senão `$HOME/.harness`; senão `$USERPROFILE/.harness`; senão `<UserHomeDir>/.harness`, a pasta pessoal que o sistema informa (`internal/harness/home.go:16-35`; o último em `:31-33`).

| Caminho | O que é | Fato |
| --- | --- | --- |
| `<home>/config.yaml` | registro de projetos e padrões; só o `dh` escreve | `internal/harness/home.go:80` |
| `<home>/projects/<nome>/` | pasta global do projeto (`global` do `dh harness-path --json`); harness dir no modo global | `internal/harness/global.go:7-12`, `internal/harness/home.go:59-79` |
| `<home>/projects/<nome>/pdocs/` | documentação do projeto; dado sempre global, nos dois modos | `internal/harness/pdocs.go:8-15` |
| `<home>/projects/<nome>/mocks/` | mocks do projeto (PRD-039); dado sempre global, conteúdo livre (como `tasks/`) | `docs/prd/PRD-040-dados-sempre-globais.md` |
| `<home>/projects/<nome>/local.yaml` | nome reservado na pasta global (dado sempre global); o Coordenador o lê e grava aí desde a 1.19.0 (§3), com recuo ao arquivo antigo do harness dir | `docs/prd/PRD-040-dados-sempre-globais.md` |
| `<home>/perfis/<nome>.md` | perfis do dono para o `dh abrir`; o `dh` só lê e não cria a pasta | `cmd/dh/abrir.go` |
| `<home>/sessions/<session-id>.json` | instantâneo de sessão gravado pelo mod; conteúdo livre | `internal/harness/home.go:38` |
| `<home>/metrics/<nome>/TRIAGE.md` | registro das decisões de triagem, uma linha por pedido; só o Coordenador escreve; não é harness dir | `internal/harness/metrics.go:7-24` |
| `<repo>/.harness/` | harness dir no modo repo; vence o modo global | `docs/adr/ADR-007-harness-global.md`, `AGENTS.md:21` |

Dentro do harness dir, os nomes de topo: `project.yaml`, `MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `FACTS.md`, `REPO-MAP.md`, `tasks/`, `prd/`, `adr/`, `rfc/` e `proposals/`. Um destes marca a pasta como harness dir: `project.yaml`, `MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `tasks`, `prd` (`internal/harness/pdocs.go:24-29`). A pasta global só com `pdocs/`, `mocks/` e `local.yaml` (ao menos um, em qualquer combinação) é dado sempre global (ADR-007, emenda; PRD-040) e não conta como harness dir; a pasta vazia conta. Os três nomes de topo da pasta global são esses; o conteúdo de `mocks/` é livre.

Na árvore do projeto: `REVIEW.md` na raiz (o guia de revisão, quando o `review_guide` aponta para ele; `.skills/project-onboarding/SKILL.md:67`) e `.worktrees/<id>/`, ignorado pelo git (`.commands/setup.md:22,47`, `.commands/build.md:35-36`).

## 5. Fora do contrato

- Agentes, skills, templates e o texto dos comandos. O `tester` (14º agente, 1.24.0) entrou como minor (ADR-017): agente novo não quebra a superfície congelada.
- Os comandos experimentais (`/dh:plan-loop`, `/dh:dream`, `/dh:improve`), os subcomandos internos (`dh validate`, `dh build`, `dh snapshot subagents`) e os subcomandos experimentais `dh triagem` e `dh decidir`.
- Os ids e o conteúdo de `tasks/` e de `sessions/`.
- Os adapters `generic` e `antigravity` (e o layout `dist/antigravity/`), que são experimentais (ADR-019). Só o adapter `claude-code` é estável.
- As mensagens de erro e o corpo do relatório do `dh doctor`, menos a linha `status:`.

## 6. Dívida registrada, fora do contrato

- `subagentStatusLine`: saiu do `settings.json` do plugin na 1.10.1, porque o Claude Code a removeu na 2.1.323 e a 2.1.346 avisa da chave. O `dh snapshot subagents` fica (interno, contrato 1.0), sem chamador; o mod grava os subagentes no instantâneo. Sai numa versão menor, sem quebra de contrato. Fato: `adapters/claude-code/plugin/settings.json`.
