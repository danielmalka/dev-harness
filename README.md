# dev-harness

## O que é

Kit portátil de desenvolvimento assistido por IA, instalado como plugin do Claude Code (e, em caráter experimental, como pacote do Antigravity CLI, `agy`): um Coordenador, agentes especialistas, skills e comandos `/dh:<comando>` que levam um pedido de ideia a entrega com revisão e verificação. Licença MIT.

O `tester` (14º agente) exercita fluxos na tela pelo Playwright MCP e devolve `passed`, `failed` ou `not-run` por fluxo, com prints em `tasks/<id>/evidence/`. Só roda a pedido do dono ou quando a tarefa marca tela, depois do `qa-verifier`. O kit não instala nem declara o MCP: o `/dh:doctor` mostra `playwright-mcp: presente`, `ausente` (com o comando de registro) ou `não observável`. No Claude Code o mod trava o `tester`: ele escreve só em `tasks/<id>/evidence/`, navega livre só em `localhost`, `127.0.0.0/8` e `[::1]`, pergunta antes de abrir outro host, nega `file:` e esquemas que não são http(s) e só chama a skill `ui-verification` (limite aceito pelo dono: redirecionamento e clique do próprio navegador não passam pelo hook, a pergunta não protege dado digitado em formulário nem o envio dele, e o `Read` do `tester` não tem trava de caminho); fora do Claude Code (OpenCode, Antigravity) essas travas valem só em prosa.

Crédito: parte do fluxo de revisão e o relatório de deriva se inspiram nas ideias do Elephant-Goldfish Model (EGM) do Google (https://github.com/google/elephant-goldfish-model, licença Apache-2.0, "not an officially supported Google product"); o kit reimplementa os mecanismos com palavras próprias e não copia texto.

## Requisitos

Claude Code 2.1.299 ou mais novo (a versão mínima, medida só nos passos sem login (instalação pelo marketplace, `dh doctor` e `claude plugin test`); uma sessão com login na 2.1.299 não foi medida; `minimum_version` no `harness-manifest.json`), autenticado, com acesso a um modelo; Git; `bash` e `python3`, que o carimbo dos documentos HTML (`stamp.sh` da skill `doc-template-html`) usa no `/dh:document` e na página de aprovação do `/dh:plan`.

## Instalar

Dentro de uma sessão do Claude Code, no projeto em que você vai trabalhar. A forma por URL baixa só o `marketplace.json`, sem clonar o repositório:

```text
/plugin marketplace add https://raw.githubusercontent.com/danielmalka/dev-harness/main/.claude-plugin/marketplace.json
/plugin install dh@dev-harness
```

A forma curta `/plugin marketplace add danielmalka/dev-harness` também funciona, mas clona o repositório inteiro (cerca de 90 MB). Variantes, instalação para um time e carga a partir de um clone: seção [Instalação do tutorial](docs/tutorial.html#instalacao).

### O `dh` no `PATH`

O plugin não põe o `dh` no `PATH`. Para usá-lo no terminal, baixe o binário da release.

Linux (em arm64, troque `amd64` por `arm64`):

```bash
mkdir -p ~/.local/bin && curl -fsSLo ~/.local/bin/dh https://github.com/danielmalka/dev-harness/releases/latest/download/dh-linux_amd64
chmod +x ~/.local/bin/dh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.profile && . ~/.profile
dh doctor
```

macOS (Apple Silicon; em Mac Intel, troque `arm64` por `amd64`):

```bash
mkdir -p ~/.local/bin && curl -fsSLo ~/.local/bin/dh https://github.com/danielmalka/dev-harness/releases/latest/download/dh-darwin_arm64
chmod +x ~/.local/bin/dh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc && . ~/.zshrc
dh doctor
```

Se o macOS bloquear o binário, rode `xattr -d com.apple.quarantine ~/.local/bin/dh`.

Windows (PowerShell):

```powershell
$d = "$env:LOCALAPPDATA\dh"; New-Item -ItemType Directory -Force $d | Out-Null
Invoke-WebRequest https://github.com/danielmalka/dev-harness/releases/latest/download/dh-windows_amd64.exe -OutFile "$d\dh.exe"
[Environment]::SetEnvironmentVariable('Path', "$d;" + [Environment]::GetEnvironmentVariable('Path','User'), 'User')
$env:Path = "$d;$env:Path"
dh doctor
```

### Trava de menção a IA (opcional)

No Claude Code, o mod só nega commit e PR com menção a IA se você ligar: `dh config set ai_mention_guard on`. O padrão é `off`; `dh config unset ai_mention_guard` volta a ele.

### Antigravity (experimental)

O `dh build` também gera `dist/antigravity/dev-harness`. Para usar no `agy`, a partir de um clone do kit:

```bash
go run ./cmd/dh build
mkdir -p <projeto>/.agents/plugins
cp -r dist/antigravity/dev-harness <projeto>/.agents/plugins/dev-harness
```

Na pasta do projeto, abra a sessão com `agy --agent coordinator --model gemini-pro-orchestrator-neon` (reserva: `--model gemini-4-neon-high`). Os comandos `/dh:<comando>` viram as skills `dh-<comando>`, chamadas por `/dh-<comando>` (por exemplo, `/dh-doctor`), e o `dh` precisa estar no PATH (o pacote não o leva). Limites: sem as travas de memória, de commit e de escrita remota (valem só em prosa), os agentes leitores ficam sem busca, e o app desktop do Antigravity não foi testado. Passo a passo e limites completos: [`adapters/antigravity/README.md`](adapters/antigravity/README.md).

## Início rápido

Na sessão, dentro do projeto, rode `/dh:doctor` e depois `/dh:setup`. O primeiro diagnostica o ambiente; o segundo escolhe o modo (`.harness/` no repositório ou pasta global `~/.harness/`) e registra o projeto. Depois use os comandos de trabalho (`/dh:discover`, `/dh:plan`, `/dh:build`, `/dh:review`, `/dh:verify`, ou `/dh:auto` para encadear). Passo a passo: [tutorial](docs/tutorial.html). Os comandos de manutenção e avaliação, de uso raro (`/dh:consolidate-memory`, `/dh:dream`, `/dh:improve`), estão na seção [Avançado do tutorial](docs/tutorial.html#manutencao). `/dh:plan-loop`, `/dh:dream` e `/dh:improve` são experimentais: podem mudar ou sair numa versão minor ([`docs/contrato.md`](docs/contrato.md), ADR-017).

A descoberta entrevista em rodadas: cada mensagem traz todas as perguntas que já podem ser respondidas, numeradas e com recomendação, e o resumo só conclui sem decisão aberta. O `/dh:auto` abre uma branch e uma PR por grupo (conjunto de Tasks que funciona sozinho sobre a `main`; Tasks dependentes formam um grupo só). Depois da segunda validação de documento, ele manda corrigir, registra cada achado e segue, e o documento corrigido vale como aprovado na etapa seguinte; só para numa contradição de produto ou nas outras paradas obrigatórias. No modo (a) a descoberta adota e registra a recomendação. Sem autorização de commit e sem worktree, a execução para depois do primeiro grupo. `dh version` imprime a versão do binário.

O kit é só pt-BR: o Coordenador responde em português, o `/dh:setup` não pergunta idioma e o PRD é escrito em pt-BR. Um `language:` antigo no `project.yaml` é ignorado (o `/dh:doctor` avisa).

### Abrir uma CLI num papel: `dh abrir`

`dh abrir <cli> <perfil> ["instrução"]` (desde a 2.0.0) abre uma sessão interativa na pasta atual, com o texto do perfil e a instrução: no próprio terminal ou, dentro do tmux, numa janela nova. CLIs: `claude`, `agy`, `codex`, `mcode` e `opencode`. Perfis do kit: `coordenador`, `pm`, `dev`, `verificador` e `tester`; para alterar ou criar um, grave `~/.harness/perfis/<nome>.md`. Funciona em projeto sem harness e não precisa do plugin na CLI; o `dh` precisa estar no PATH. Ele não passa flag de permissão: numa pasta nova, a CLI pode pedir a sua confirmação antes de executar a instrução. As permissões da sessão são as que você já configurou na CLI.

`--model <nome>` (desde a 2.1.0; também `--model=<nome>`) escolhe o modelo só da sessão aberta, pela flag `--model` de `claude`, `codex`, `agy` e `mcode` (no `mcode`, `<provedor/modelo>`); os modelos de subagentes não mudam. O `opencode` interativo não tem essa flag e é recusado. `--help` ou `-h` mostram o uso. Qualquer outro argumento iniciado por `-` é recusado, então a instrução não pode começar com `-`.

| Papel | Perfil | O que faz |
|---|---|---|
| Coordenador | `coordenador` | generalista: segue o fluxo atual do dh e abre os outros agentes, sem vários terminais |
| Dev | `dev` | implementa a partir de PRD ou Tasks e atualiza a documentação do projeto |
| QA | `verificador` | confere de forma cega a aderência ao PRD ou às Tasks, documentação inclusive |
| Tester | `tester` | abre a tela e/ou chama APIs, com prints e avaliação do retorno |
| Product Discovery | `pm` | entrevista você e escreve o PRD ou as Tasks |

Um fluxo na mesma worktree, uma sessão nova por papel:

```bash
dh abrir claude pm "quero exportar o relatório em CSV; grave o PRD em docs/prd/PRD-012.md" --worktree feat-12
dh abrir claude dev "implemente docs/prd/PRD-012.md" --worktree feat-12
dh abrir codex verificador "confira contra docs/prd/PRD-012.md" --worktree feat-12
dh abrir agy tester "app em http://localhost:3000; aceite em docs/prd/PRD-012.md" --worktree feat-12
```

Para não alternar terminais, abra só `dh abrir claude coordenador "..."`. Para sobrescrever um perfil, grave `~/.harness/perfis/<nome>.md` (ou `$DH_HOME/perfis/`) com o texto inteiro; ele substitui o do kit, não soma.

Ainda não existe pela CLI: o processo de grill-me e o disparo da revisão cega. `dh abrir <cli> verificador` abre só o perfil: não monta pacote cego, e a cegueira é a sessão nova sem o relato do dev.

Com `--worktree <nome>` (ou `--worktree=<nome>`), a sessão abre em `.worktrees/<nome>` do checkout principal, e duas CLIs podem trabalhar na mesma. Se ela não existe, o `dh` lista as existentes e pergunta se cria `.worktrees/<nome>`, dizendo de qual branch (ou commit, com HEAD destacado) a nova nasce; com `s`, cria a branch `<nome>` a partir do HEAD da pasta atual. Uma pasta em `.worktrees/<nome>` que o git não lista como worktree é recusada. Sem terminal interativo, sai com erro. O `dh` não remove worktree.

## Atualizar

O plugin vem da tag fixada em `.claude-plugin/marketplace.json`. Para uma versão nova, atualize o marketplace (`claude plugin marketplace update dev-harness`) e o plugin (`claude plugin update dh@dev-harness`); confira com `/dh:doctor`. As mudanças de cada versão estão em [`CHANGELOG.md`](CHANGELOG.md).

## Desinstalar e remover dados

1. Na sessão: `/plugin uninstall dh@dev-harness`. Isso remove o plugin; não apaga seus dados.
2. Marketplace: o `uninstall` deixa o marketplace registrado. Remova-o com `/plugin marketplace remove dev-harness` na sessão, ou `claude plugin marketplace remove dev-harness` no terminal.
3. Cache do plugin: nem o `uninstall` nem o `marketplace remove` apagam `~/.claude/plugins/cache/dev-harness/` (medido na CLI 2.1.337). Apague essa pasta à mão.
4. Pasta global: apague `~/.harness` (ou o caminho de `DH_HOME`) para remover o registro de projetos, os registros do modo global e os snapshots.
5. Se você adicionou `~/.harness` em `additionalDirectories` no `~/.claude/settings.json`, remova essa entrada.
6. Em cada repositório em modo repositório: apague a pasta `.harness/` (memória, tarefas, PRDs e ADRs do projeto). O kit nunca a apaga sozinho.
7. Nos dois modos, o `/dh:setup` deixa na árvore do repositório o `REVIEW.md` e a linha `.worktrees/` do `.gitignore` (tabela abaixo) e, se você aceitou, as linhas que acrescentou ao `AGENTS.md`. Eles estão no git do projeto e o kit não os apaga: quem quiser removê-los apaga o arquivo e as linhas e faz o commit. No modo repositório, o relatório do setup também lista os arquivos "sempre globais" (`pdocs/`, `mocks/`, `local.yaml` e `TRIAGE.md`, fora do repositório; o `local.yaml` é lido ali, com recuo ao arquivo antigo do harness dir) e os "sugerido para o git" (`project.yaml`, `RISKS.md`, `FACTS.md`, `REPO-MAP.md` e `adr/`; você decide se versiona, o kit não escreve o `.gitignore`), e lembra de acrescentar `~/.harness` a `additionalDirectories`.

## O que o kit grava e onde

No modo global, a pasta `~/.harness/` (`DH_HOME` muda o lugar) é única por máquina e por ambiente; `.harness/` no repositório vence quando existe. Detalhes na seção "Modo global" do [tutorial](docs/tutorial.html).

| Onde | O que | Quem grava |
| --- | --- | --- |
| `<repositório>/.harness/` | modo repositório: MEMORY, EPOCHAL, RISKS, `project.yaml`, tarefas, PRDs, ADRs, propostas do `/dh:dream` | Coordenador e comandos `/dh:` |
| `~/.harness/config.yaml` | registro de projetos e padrões (`mode`, `worktree`) | só o `dh` (`dh config`, `dh link`) |
| `~/.harness/projects/<nome>/` | pasta global do projeto (campo `global` de `dh harness-path --json`; `""` no modo `none`); no modo global, também os mesmos registros do `.harness/` | Coordenador e comandos `/dh:` |
| `<repositório>/REVIEW.md` | guia de revisão, criado quando falta e nunca sobrescrito; em modo global, o setup grava na árvore só ele, a linha `.worktrees/` do `.gitignore` e, com o seu sim, as linhas que acrescenta ao `AGENTS.md` do projeto | `/dh:setup` (o Coordenador copia o template, ADR-018) |
| `<pasta do harness>/FACTS.md` | fatos curtos do sistema com evidência `caminho:linha` (até 150 linhas, 12 KB); é dica, o código vence | Coordenador (candidatos); o curador `docs-guide` confirma |
| `<pasta do harness>/REPO-MAP.md` | mapa derivado do repositório, até 240 linhas, com a parte `## 7. Como provar` | `docs-guide` no bootstrap opcional |
| `~/.harness/perfis/<nome>.md` | os seus perfis do `dh abrir` (vencem os do kit) | você; o `dh` só lê |
| `~/.harness/sessions/` | snapshot por sessão do Claude Code (`dh snapshot prune` apaga os com mais de 7 dias) | mod do plugin |
| `~/.harness/projects/<nome>/pdocs/` | documentação HTML do projeto (`/dh:document pdocs`); dado sempre global, nos dois modos | docs-guide |
| `~/.harness/projects/<nome>/mocks/` e `local.yaml` | dados sempre globais, nos dois modos (nomes reservados na pasta global; conteúdo de `mocks/` livre). A pasta global que tem só `pdocs/`, `mocks/` e `local.yaml` não conta como harness dir | `/dh:` e o dono (desde a 1.19.0 o Coordenador lê e grava o `local.yaml` ali; se só existir o `<repo>/.harness/local.yaml` antigo, ele o lê, avisa e, com o seu sim, copia sem apagar a origem) |

Como o `FACTS.md`, o §7 do `REPO-MAP.md` com a prova dos comandos, as linhas que o setup acrescenta ao `AGENTS.md` do projeto e a trava de hash do `MEMORY.md` funcionam: [tutorial, "Como o kit grava os registros"](docs/tutorial.html#registros). Worktree de desenvolvimento e página de aprovação do `/dh:plan`: [tutorial, "Configuração"](docs/tutorial.html#configuracao).

## Desligar

- Plugin: `claude plugin disable dh@dev-harness` (ou desinstale, como acima); o mod e as travas saem junto.
- Não há chave por hook para o mod nem para a trava de commit: desligar é desabilitar o plugin inteiro.

## Se algo falhar

- Rode `/dh:doctor` na sessão ou `dh doctor` no terminal; ele aponta o que falta. O plugin não põe o `dh` no `PATH` do seu terminal: instalado pelo marketplace, ele fica em `~/.claude/plugins/cache/dev-harness/dh/<versão>/bin/dh` (a pasta muda a cada versão) e, num clone, em `dist/claude-code/dev-harness/bin/dh`. No Windows, chame o invólucro `bin\dh.cmd` da mesma pasta. Chame pelo caminho, ou crie um alias e refaça-o depois de atualizar.
- `dh: sem o programa dh para <plataforma>`: o pacote não traz o binário da sua plataforma, e o `bin/dh` sai com código 1. Reinstale o plugin.
- Plugin não encontrado: confira `/plugin marketplace add ...` e `/plugin install dh@dev-harness`; ao carregar de um clone, não use `~` entre aspas em `--plugin-dir` (o Claude ignora o plugin em silêncio).
- Não resolveu: abra uma issue em [GitHub Issues](https://github.com/danielmalka/dev-harness/issues). Vulnerabilidade: ver [`SECURITY.md`](SECURITY.md).

## Usar junto com

Opcional; o kit não precisa de nenhum dos dois.

- [`danielmalka/malka-claude-mods`](https://github.com/danielmalka/malka-claude-mods): mods visuais do Claude Code (status line, menu, Zen, Mode) que saíram deste kit na 0.29.0.
- [`akitaonrails/ai-memory`](https://github.com/akitaonrails/ai-memory): memória de longo prazo e handoff entre CLIs de código.

## Mapa da documentação

- [Tutorial](docs/tutorial.html): comece por aqui. [Roadmap](docs/roadmap.html) e [`CHANGELOG.md`](CHANGELOG.md): o que foi entregue e o que vem.
- [`docs/contrato.md`](docs/contrato.md): o que congelou na 1.0.0 (comandos estáveis e experimentais, subcomandos públicos do `dh`, saídas, chaves dos três YAML e layout) e o que fica livre ([ADR-017](docs/adr/ADR-017-contrato-1.0.md)).
- `docs/prd/`, `docs/adr/` e `docs/discovery/`: histórico de design, em pt-br.
- `evals/`: histórico de medição; não é preciso para usar o kit. Os evals não rodam na CI: o workflow `evals` é só manual (`workflow_dispatch`), para medir uma funcionalidade durante a implementação. O impacto do plugin inteiro (com e sem o `dh`) se mede por [`evals/ab-impact/`](evals/ab-impact/README.md).
- [`docs/plano-produto.html`](docs/plano-produto.html): plano de produto, em pt-br e interno.

## Para quem contribui

Esta seção é só para quem mantém o kit; quem usa não precisa dela. Regras completas em [`CONTRIBUTING.md`](CONTRIBUTING.md). Requer Go 1.22+ (e Python 3 para a fixture `slice-01` e para o `stamp.sh` da `doc-template-html`).

```bash
go test ./...
go run ./cmd/dh build
go run ./cmd/dh validate .
```

`dh build` e `dh validate` são subcomandos internos, de manutenção do kit, assim como `dh snapshot subagents` (o Claude Code não o chama mais desde a 2.1.323; o mod grava os subagentes no instantâneo): ficam fora do contrato do `dh` e podem mudar sem aviso. O `dh triagem` (`antes`, `depois`, `fim`) é experimental desde a 1.9.0: as três chamadas do caminho curto do nível simples; só a sessão principal o roda. Desde a 1.10.0 o `depois` também decide se o `qa-verifier` é dispensado (selo `provado`, ADR-022) e lê o diff sem escrever nada com `--pr` ou `--sinais`. O `dh decidir` é experimental: `--validar` (desde a 1.11.0) confere o `perguntas.json` e o `respostas.json` do formulário de decisões (PRD-038); desde a 1.13.0, sem `--validar`, sobe um servidor local em `127.0.0.1` e devolve o `respostas.json` no stdout (saídas 0 enviou, 1 erro, 2 cancelou, 3 `--espera` esgotada); desde a 1.14.0, `--sem-navegador` só imprime a URL (para túnel `ssh -L`), `--respostas <arquivo|->` valida um arquivo sem servidor e `--gravar` guarda a cópia em `docs/decisoes/` do repositório. Os públicos são `version`, `abrir`, `doctor`, `harness-path`, `link`, `projects`, `config`, `memory`, `facts` e `snapshot prune`.

| Caminho | Papel |
| --- | --- |
| `.agents/` `.commands/` `.skills/` `templates/` `profiles/` | Fontes canônicas |
| `cmd/dh`, `internal/` | Binário Go `dh`. `go run ./cmd/dh build` gera `dist/claude-code/dev-harness` e `dist/antigravity/dev-harness` |
| `dist/` | Pacote gerado. Não editar. |
| `adapters/` | Mapeamento para o Claude Code (`claude-code/`), o pacote do Antigravity CLI, experimental (`antigravity/`, ver [`adapters/antigravity/README.md`](adapters/antigravity/README.md)), e uso manual em outra IA, experimental e sem paridade (`generic/`, ver [`adapters/generic/README.md`](adapters/generic/README.md)) |

Carregar a partir do clone, no projeto em que você vai trabalhar:

```bash
claude --plugin-dir "$HOME/caminho/do/clone/dist/claude-code/dev-harness" --agent coordinator
```

Use `$HOME/...` ou o caminho completo, nunca `~` entre aspas. Se o runtime exigir o nome qualificado, use `--agent dh:coordinator`. Diagnóstico sem o Claude: `dist/claude-code/dev-harness/bin/dh doctor dist/claude-code/dev-harness`. Templates de trabalho: [`docs/tutoriais/templates.html`](docs/tutoriais/templates.html).
