# ADR-019 · Adapter do Antigravity CLI (`agy`) gerado pelo `dh build`

| Campo | Valor |
|---|---|
| Status | proposto |
| Data | 2026-12-07 |
| Decisor | Daniel Malka (dono), escolhas registradas no estudo da T-910 |
| Origem | T-910 (estudo do `agy` 1.5.25, no harness dir: `tasks/T-910/estudo-agy.md`); PRD-036 (`docs/prd/PRD-036-adapter-antigravity.md`) |
| Reversibilidade | barata enquanto experimental: um adapter e uma saída a mais no `dh build`, fora do contrato 1.0 (ADR-017) |
| Relação | segue o ADR-001 (scripts em Go no `dh`), o ADR-005/006 (mods TS só em `hooks/` do Claude Code) e o ADR-017 (marcação de experimental) |

## 1. Contexto

- Pergunta: o DH roda no `agy` por um pacote próprio, gerado das fontes canônicas, ou pelo que já existe (adapter `generic` em prosa, ou o pacote do Claude Code convertido pelo `agy plugin install`)?
- Fato (estudo, item 3): `agy plugin install` de uma cópia de `dist/claude-code/dev-harness` aceita as 24 skills e converte os 20 comandos em skills, mas o loader descarta os 13 agentes (`Invalid model tier sonnet|opus|haiku`). Com `model` trocado por `flash`/`pro`, o `agy plugin validate` passa (44 skills, 13 agentes).
- Fato (item 4): `model` de agente aceita só `flash`, `pro` e `inherit` (padrão `inherit`, o modelo da sessão principal); nomes concretos como `gemini-4-neon-high` e `gemini-pro-orchestrator-neon` são recusados no agente e só valem na sessão principal (`--model`, item 6).
- Fato (item 2): só o agente que lista `invoke_subagent` em `tools` recebe a lista de subagentes e pode delegar; a sessão principal roda um agente com `agy --agent <nome>`.
- Fato (item 7): as travas do DH são um mod TypeScript (`adapters/claude-code/plugin/hooks/hooks.json`); a conversão do `agy` só traduz hooks de comando, então as travas somem sem aviso. Hook de comando do `agy` falha aberto: negar é sair 0 com `{"decision":"deny"}`.
- Fato (item 8): o `agy plugin validate` avisa que `skills/external-clis/SKILL.md` (25713 bytes) e `skills/project-onboarding/SKILL.md` (27180 bytes) passam do limite de 24000 bytes; só o começo é carregado.
- Hipóteses (item 9, não verificadas): (a) os nomes de ferramenta do Claude em `tools:` (`Read`, `Grep`, `Agent`, `SendMessage`, `Monitor`…) valem no `agy`; (b) `--agent coordinator` funciona junto com `--model gemini-pro-orchestrator-neon`. Também não verificados: o modelo que um agente `inherit` recebe numa sessão Orchestrator e a carga do mesmo plugin no app Antigravity.
- Forças: não perder os 13 agentes; não manter uma segunda cópia à mão das fontes (`dist/` é gerado); o dono quer o mínimo de travas para testar primeiro ("primeiro quero testar e ver funcionar, depois ir lapidando").

## 2. Opções consideradas

| Dimensão | A · adapter `antigravity` gerado pelo `dh build` | B · só o adapter `generic` | C · `agy plugin install` do pacote do Claude Code |
|---|---|---|---|
| Agentes | os 13, com `model` traduzido | colados à mão, um por tarefa | 0: o loader descarta os 13 |
| Travas | só a de despacho, por configuração | nenhuma, só prosa | nenhuma, e sem aviso de que sumiram |
| Custo de construir | uma saída a mais no build, com tradução de frontmatter | nenhum | nenhum |
| Custo de operar | copiar `dist/antigravity/dev-harness` para `<projeto>/.agents/plugins/dev-harness` (plugin de workspace), uma vez por projeto | manual a cada sessão | quebra em silêncio |

## 3. Decisão

- Escolhida: A. Novo `adapters/antigravity/` e saída `dist/antigravity/dev-harness`, gerada pelo `dh build` das mesmas fontes (`.agents/`, `.skills/`, `.commands/`, `templates/`, `profiles/`). Nasce **experimental** (ADR-017): linha em `docs/contrato.md` §5 e no CHANGELOG; só o `claude-code` segue estável.
- Tradução de `model` no build: `sonnet` e `opus` → `inherit`; `haiku` (`repo-scout`, `docs-guide`) → `flash`. O modelo concreto se escolhe na sessão principal: `agy --agent coordinator --model gemini-pro-orchestrator-neon`, senão `--model gemini-4-neon-high` (hipótese (b) do §1, conferida no §5).
- Trava de despacho por configuração: `invoke_subagent` só nas `tools` do `coordinator`; nenhum outro agente gerado o lista. As `tools` dos especialistas saem traduzidas só para nomes que existem no `agy` (§5); os leitores (`repo-scout`, `reviewer`, `document-validator`) ficam com `read_file` e `send_message`. Substitui, neste adapter, a trava de runtime do RISK-001.
- Primeira versão sem hooks: o pacote não traz `hooks.json`. As travas de memória (`MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `FACTS.md`) e de commit ficam em prosa, como no `generic`, e o README do adapter diz isso.
- Instalação por cópia para `<projeto>/.agents/plugins/dev-harness`, no lugar do `agy plugin install` global: no escopo global o `agy` exclui os 13 agentes por orçamento de contexto e o `coordinator` não despacha (`tasks/T-910/reports/t912-1.md`, item 7; `debug-1.md`, s4). Sem binário do `dh` no pacote do `agy`: a cópia leva só a pasta do pacote, e o README do adapter diz como usar o `dh` do PATH ou de `dist/claude-code/dev-harness/bin/`. Descartada a cópia de `bin/` no pacote: somaria cerca de 19 MB de binários commitados (ADR-001) por uma cópia idêntica à do pacote do Claude Code.
- Motivo decisivo: é a única opção que entrega os 13 agentes e uma trava de despacho real sem manter fonte duplicada.
- Descartada B: sem agentes nativos nem trava alguma; não usa o que o `agy` oferece (item 1 e 2).
- Descartada C: descarta os 13 agentes e as travas sem aviso (itens 3 e 7).
- Preferência declarada: nenhuma; terminal primeiro é escolha do dono, o app Antigravity fica para depois.

## 4. Consequências

- Fica mais fácil: usar o DH no `agy` com os mesmos agentes, skills e comandos; uma mudança nas fontes chega aos dois pacotes no mesmo build.
- Fica mais difícil: o build passa a ter duas saídas, e a de `agy` não é cópia literal (frontmatter traduzido), então a comparação de cópia precisa pular `agents/` nesse pacote.
- Dívida assumida: sem trava de memória nem de commit até o uso pedir. Quando vierem, serão hooks de comando que chamam o `dh` (Go, ADR-001), nunca mod TS; o desenho fica para outro ADR, que precisa tratar o fato de que o hook falha aberto (só nega quem sai 0 com `{"decision":"deny"}`; um `dh` ausente ou com erro deixa passar).
- Limite de 24000 bytes por `SKILL.md` no `agy` (fato do item 8): a fatia de build divide `external-clis` e `project-onboarding` nas fontes, sem perder texto (o excedente vai para `references/` da própria skill), e o mesmo texto serve aos dois pacotes. Uma skill nova acima do limite volta a ser cortada; o aviso do `validate` é o sinal.
- Instalação por projeto e descrições curtas, só no pacote do `agy`: o build emite a `description` de cada agente com uma frase, sem blocos de exemplo, com soma até 2500 caracteres, e o README manda copiar o pacote para `<projeto>/.agents/plugins/dev-harness`. Só a combinação das duas deu 13 de 13 agentes e despacho funcionando (`debug-1.md`, s7); só uma delas deu 0 ou 1 de 13 (s4, s5). As fontes e o pacote do Claude Code não mudam. Não há instalação global.
- Sem `dh` no pacote: quem usa só o `agy` precisa do `dh` no PATH ou de um clone com `dist/claude-code` gerado.
- Contratos afetados: nenhum item estável do contrato 1.0; `dh build` é interno. Entra a linha experimental do adapter em `docs/contrato.md`.
- Onde o código do build muda (fatia seguinte, não aqui):
  - `internal/build/build.go`: `Build` passa a gerar também `dist/antigravity/dev-harness` (cópia das fontes, `plugin.json` na raiz, sem `.claude-plugin/` nem `hooks/`, manifesto com `runtime.primary` `antigravity`).
  - `internal/build/antigravity.go` (novo; `build.go` já tem 665 linhas): tradução do frontmatter dos agentes (`model` e `tools` do `coordinator`).
  - `internal/build/build_test.go`: casos da tradução de `model`, de `invoke_subagent` só no `coordinator` e da ausência de hooks.
  - `internal/kit/validate.go`: `detectLayout` reconhecer o pacote do `agy` (`plugin.json` na raiz) para a validação do pacote gerado.
  - `adapters/antigravity/README.md` (novo): carga, modelo da sessão, o que não cobre.

## 5. Validação

- Prova: `go run ./cmd/dh build` gera os dois pacotes e `go test ./internal/build/ ./internal/kit/` passa; depois, `agy plugin validate dist/antigravity/dev-harness` sem agente descartado (13 agentes) e o teste real numa pasta de exemplo: o `coordinator` despacha um especialista e um especialista não consegue despachar.
- Tamanho: nenhum aviso de tamanho no `agy plugin validate dist/antigravity/dev-harness`.
- Hipótese (a), nomes de ferramenta: falhou em parte no teste real (`tasks/T-910/reports/t912-1.md`, item 9). `read_file`, `send_message`, `invoke_subagent`, `run_command`, `write_file`, `edit_file` existem; `grep_search`, `find_by_name`, `list_dir` e `read_url_content` não, e os leitores ficam com `read_file` e `send_message`. Saída acionada: o build traduz ou omite as `tools` dos especialistas (tabela de tradução, ou só o necessário para a trava de despacho no `coordinator`).
- Hipótese (b), sessão Orchestrator: confirmada (`t912-1.md`, item 1): `agy --agent coordinator --model gemini-pro-orchestrator-neon` abre a sessão como Coordenador; `--model gemini-4-neon-high` também abre e fica como reserva.
- Sinal de falha: `agy agents` listando menos de 13; um especialista recebendo a lista de subagentes; o `coordinator` sem ferramentas de leitura e escrita; aviso de tamanho no `validate`.

## 6. Documentação afetada

- `README.md:104-105`: a linha do `dh build` e a de `adapters/` passam a citar `dist/antigravity/dev-harness` e `antigravity/` (experimental).
- `docs/contrato.md` §5: o adapter `antigravity` é experimental.
- `CHANGELOG.md`: a entrada da versão com o adapter novo, experimental.
- `adapters/antigravity/README.md` (novo): carga, modelo da sessão, o `dh` fora do pacote e o que não cobre.
- `AGENTS.md`: sem mudança.

## 7. Revisar quando

- O uso pedir as travas de memória ou de commit (abre o ADR dos hooks via `dh`).
- O `agy` aceitar nomes concretos de modelo no agente, ou mudar o significado de `inherit` numa sessão Orchestrator.
- O app Antigravity (desktop) entrar no escopo, ou o adapter ganhar uso medido para virar estável (minor, ADR-017).

## 8. Referências

- `docs/prd/PRD-036-adapter-antigravity.md`
- `docs/adr/ADR-001-runtime-go.md`, `docs/adr/ADR-005-trava-de-runtime-por-mod.md`, `docs/adr/ADR-006-painel-e-travas-de-commit.md`, `docs/adr/ADR-017-contrato-1.0.md`
- `adapters/generic/README.md`, `adapters/claude-code/plugin/hooks/hooks.json`, `internal/build/build.go:81-264`, `internal/kit/validate.go:180-191`
