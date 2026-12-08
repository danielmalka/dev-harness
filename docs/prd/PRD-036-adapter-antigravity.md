# PRD-036 · Adapter do Antigravity CLI (`agy`), primeira versão

| Campo | Valor |
|---|---|
| Status | entregue em 2026-12-08 |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-07 / 2026-12-08 |
| Tickets | T-910 (descoberta); os demais a definir pelo planejador |
| Origem | Estudo T-910 (`tasks/T-910/estudo-agy.md` no harness dir, `agy` 1.5.25, 2026-12-07) e decisões do dono na mesma data |
| Depende de | ADR-017 (contrato 1.0, experimental), ADR-005 (travas por mod), ADR-011 (kit só pt-BR) |

## 1. Problema

Hoje o kit só roda inteiro no Claude Code. O dono quer usar o Dev Harness no Antigravity CLI (`agy`), primeiro no terminal e depois no app desktop.

Fatos medidos (estudo T-910):

- O `agy plugin install` de `dist/claude-code/dev-harness` instala 24 skills e converte 20 comandos em skills.
- O loader do `agy` descarta os 13 agentes: o campo `model` aceita só `flash`, `pro` e `inherit`, e o kit usa `sonnet`, `opus` e `haiku`.
- O `agy plugin validate` avisa que `external-clis` (25713 bytes) e `project-onboarding` (27180 bytes) passam de 24000 bytes, e só o começo é carregado.
- As travas do kit são um mod TypeScript. A conversão do `agy` só traduz hooks de comando, então as travas somem sem aviso.

Fato medido (teste real T-912, 2026-12-07): o `agy` tem as ferramentas `read_file`, `write_file`, `edit_file`, `run_command`, `invoke_subagent`, `update_steps`, `search_web` e `send_message`. Não existem `grep_search`, `find_by_name`, `list_dir` nem `read_url_content`.

## 2. Solução

O `dh build` passa a gerar também `dist/antigravity/<pacote>/`, a partir das fontes canônicas. O dono instala o pacote copiando-o para `<projeto>/.agents/plugins/dev-harness`. O `agy plugin validate` aprova o pacote. A sessão principal roda o `coordinator`.

Esta versão não tem hooks nem mod. A única restrição é `invoke_subagent` só no `coordinator` (R6). O dono quer ver o kit funcionar antes de lapidar (decisão do dono, 2026-12-07).

## 3. Regras

### Geração

- R1 O `dh build` deve gerar `dist/antigravity/<pacote>/` a partir de `.agents/`, `.skills/`, `.commands/`, `templates/` e `profiles/`. Ninguém deve editar `dist/antigravity/` à mão.
  - Quando o `dh build` roda duas vezes sem mudar a fonte, então a segunda rodada não deve mudar nenhum arquivo de `dist/`.
- R2 O pacote deve ter um `plugin.json` nativo do `agy` na raiz.
- R3 Quando se roda `agy plugin validate dist/antigravity/<pacote>`, então o comando deve sair sem erro e sem aviso.
- R4 Quando o pacote é copiado para `<projeto>/.agents/plugins/dev-harness`, então o `agy agents` deve listar os 13 agentes do kit. O `agy plugin install` (escopo global) não é o caminho de instalação: ele exclui os agentes por orçamento de contexto.

### Tradução

- R5 O `model` de cada agente deve ser traduzido assim: `sonnet` e `opus` viram `inherit`; `haiku` (`repo-scout`, `docs-guide`) vira `flash`. Nenhum agente do pacote deve ter outro valor de `model`.
  - No pacote do `agy`, cada agente deve ter `description` de uma frase, sem exemplos, e a soma das 13 `description` deve ter até 2500 caracteres.
- R6 O `tools` de cada agente deve ser traduzido para as ferramentas do `agy`. Só o `coordinator` deve ter `invoke_subagent` em `tools`; nenhum outro agente deve ter.
  - A tabela de `tools` deve usar só nomes que existem no `agy`; os agentes leitores (`repo-scout`, `reviewer`, `document-validator`) ficam com `read_file` e `send_message`.
  - Quando o `coordinator` despacha, então a trava de despacho vem da configuração do `agy`, e não de um mod.
- R7 Cada comando de `.commands/` deve virar uma skill do pacote.
- R8 `external-clis` e `project-onboarding` devem ser divididas nas fontes (`.skills/`), com o excedente em `references/` da própria skill, sem perder texto. Cada `SKILL.md` deve ficar com até 24000 bytes, nos dois pacotes (`claude-code` e `antigravity`).
- R9 O pacote não deve incluir o binário `dh`, para não somar cerca de 19 MB ao git. O README do adapter deve dizer como usar o `dh` do PATH ou de `dist/claude-code/dev-harness/bin/`.
- R10 O pacote não deve ter `hooks.json` nem mod. A única restrição é `invoke_subagent` só no `coordinator` (R6) (decisão do dono, 2026-12-07).

### Uso e prova

- R11 O README do adapter deve documentar a sessão principal: `agy --agent coordinator --model gemini-pro-orchestrator-neon`. Quando o modelo `gemini-pro-orchestrator-neon` não está disponível, então o README manda usar `gemini-4-neon-high`.
- R12 Depois do build, um teste real numa pasta de exemplo deve rodar com o pacote copiado para `<projeto>/.agents/plugins/dev-harness` e conferir:
  1. `agy --agent coordinator --model gemini-pro-orchestrator-neon` abre a sessão com o `coordinator`; se esse modelo falhar, `--model gemini-4-neon-high` serve, e o resultado anota o modelo usado;
  2. o `coordinator` despacha um especialista com sucesso, e a resposta volta; um especialista despachado não consegue despachar outro;
  3. os nomes de ferramenta de `tools:` traduzidos (R6) funcionam num subagente, com uma leitura de arquivo;
  4. o modelo que um subagente `inherit` recebe numa sessão Orchestrator, só anotado no resultado (este item não falha);
  5. uma skill vinda de comando roda.
  - Quando um item de 1, 2, 3 ou 5 falha, então o PRD não passa a `entregue`; o planejador abre ticket de correção.
  - O resultado do teste (comando, saída, data) deve ficar no relatório da tarefa. Sem teste real, ninguém deve declarar o adapter pronto.
- R13 Este PRD não deve rodar o `agy` com a conta do dono além do teste de R12. A checagem do app desktop fica pendente, fora de R12.

### Contrato

- R14 O adapter `antigravity` e o layout `dist/antigravity/` entram como experimentais (ADR-017). `docs/contrato.md` deve listá-los na seção 5, "Fora do contrato", ao lado do adapter `generic`.
  - Quando o PR roda `go test ./...`, então o `contrato_test.go` deve passar sem mudar as seções 1 e 2.

### Docs, versão e checagens

- R15 Os docs dizem uma coisa só: o README do adapter novo, o `CHANGELOG.md`, `docs/contrato.md` (R14) e o `docs/tutorial.html`, se ele lista adapters, descrevem a mesma coisa.
- R16 O PR roda `go test ./...`, `go vet ./...`, `go run ./cmd/dh validate .` e `go run ./cmd/dh build` sem diferença em `dist/` depois do commit. Como o PR toca `cmd/` e `internal/`, a prova de clone limpo é obrigatória.
- R17 A versão sobe uma menor, em `internal/build/build.go`, em `.claude-plugin/marketplace.json` e em `harness-manifest.json`, com entrada datada no `CHANGELOG.md`.

Fora de escopo (decisão do dono, 2026-12-07):

- travas de memória e de commit (`dh hook`, em Go, versão seguinte);
- travas de `gh` e de push;
- linha de status;
- app Antigravity desktop: alvo seguinte; esta versão só anota a checagem (o mesmo plugin carrega no app?);
- paridade com o Claude Code.

## 4. Docs

- `adapters/antigravity/README.md` (novo): instalação, sessão principal, limites (R10, R11).
- `CHANGELOG.md`: entrada da versão (R17).
- `docs/contrato.md`, seção 5: adapter e layout experimentais (R14).
- `docs/tutorial.html`: só se listar adapters (R15).
- `docs/adr/`: ADR do adapter, antes da fatia de build (plano aprovado pelo dono em 2026-12-07).
- Código, não doc: `internal/build/` gera o pacote (R1 a R9). O `AGENTS.md` fica igual.

## Apêndice

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Instalar `dist/claude-code/dev-harness` direto no `agy` | O loader descarta os 13 agentes por causa do `model` (fato do estudo). |
| Editar `model` à mão no pacote instalado | Some a cada build; o PRD exige geração (R1). |
| Portar as travas já nesta versão | O dono quer o mínimo de travas e ver funcionar primeiro. |

### Riscos e decisões pendentes

- Risco: ferramentas de `tools:` mal traduzidas deixam subagentes sem ferramenta · mitigação: teste real (R12, item 3).
- Risco: `--agent` não combina com `--model gemini-pro-orchestrator-neon` (não verificado) · mitigação: R12, item 1; plano B `gemini-4-neon-high`.
- Risco: sem travas, o `agy` pode escrever em `MEMORY.md`, `EPOCHAL.md` ou `RISKS.md`, e commitar sem a prova de gate · mitigação: aceito pelo dono nesta versão; o README avisa.
- Fato: a tabela de tradução de `tools:` está no plano e no código da fatia de build; não é decisão pendente.
- Premissa do Coordenador, que o dono pode reverter: o `<pacote>` é `dev-harness` (`dist/antigravity/dev-harness/`).

## Resumo executado

Escrito em 2026-12-07 sobre o commit candidato da branch `feat/agy-adapter`, antes da revisão de código e do merge. Fontes: relatórios de T-910 no harness dir (`tasks/T-910/reports/`: `t912-1.md`, `debug-1.md`, `t912-2.md`, `t912-3.md`) e o estado da árvore. Os resultados do gate (QA rodada 3 aprovada) vêm do Coordenador; este resumo não os reexecutou.

**Entregue.** O `dh build` gera `dist/antigravity/dev-harness/` (13 agentes traduzidos, 24 skills mais 20 comandos como skills, `plugin.json` na raiz, sem hooks, mod nem binário), instalado por cópia em `<projeto>/.agents/plugins/dev-harness`, e o teste real (R12) abriu a sessão do `coordinator`, despachou um especialista, leu e escreveu arquivo e executou a skill `doctor` de ponta a ponta.

**Regras.**

- R1 Honrada. `internal/build/antigravity.go` gera a 2ª saída das fontes canônicas; `TestAntigravityBuildIsIdempotent` compara duas rodadas; `GENERATED.txt` avisa contra edição manual.
- R2 Honrada. `dist/antigravity/dev-harness/plugin.json` (`name`, `version` 1.1.0, `description`); `TestAntigravityPackage`, subteste de layout.
- R3 Honrada. `agy plugin validate --strict` passou sem erro e sem aviso no QA rodada 3 (13 agentes, 44 skills; só a nota informativa "no logo"); o README do adapter e o CHANGELOG registram o mesmo.
- R4 Honrada, com o caminho de cópia. Instalado como plugin de workspace, "Available subagents" lista os 13 (`t912-2.md`). No `agy plugin install` global o `agy` instalou 13, mas os excluiu do prompt por orçamento (`t912-1.md` itens 2 e 7; `debug-1.md` s4); por isso a regra e o ADR-019 passaram a mandar copiar.
- R5 Honrada. `agyModels` (`sonnet` e `opus` para `inherit`, `haiku` para `flash`); `repo-scout` sai com `model: flash`; `description` de uma frase e soma até 2500 caracteres conferidas por teste (medido 2,2k em `debug-1.md` s7).
- R6 Honrada. Só o `coordinator` lista `invoke_subagent` (teste de R6); leitores com `read_file` e `send_message`. No teste real, `repo-scout` disse não ter ferramenta de despacho (`t912-2.md`).
- R7 Honrada. Teste compara cada `.commands/<id>.md` com `skills/<id>/SKILL.md` do pacote.
- R8 Honrada. `external-clis` e `project-onboarding` divididas nas fontes (`references/referencia-erros-exemplo.md` e `references/bootstrap-e-fatos.md`, também em `dist/claude-code`); teste de 24000 bytes sobre fontes e pacote.
- R9 Honrada. Manifesto com `binaries` vazio; teste exige ausência de `bin/`; README do adapter, seção "O `dh` fora do pacote".
- R10 Honrada. Teste exige ausência de `hooks`, `hooks.json`, `.claude-plugin` e `settings.json`.
- R11 Honrada. README do adapter traz o comando e a reserva `gemini-4-neon-high`; o comando foi o usado nas sessões do teste (`t912-2.md`).
- R12 Honrada. Itens 1, 2, 3 e 5 passaram e o item 4 só pôde ser anotado (veja a evidência abaixo). O item 5 passou na rodada 3 (`t912-3.md`): a skill `doctor` executou até o fim. Limite conhecido: 95 skills globais do dono seguem excluídas por orçamento, e a skill depende do `dh` no PATH, como o README do adapter diz.
- R13 Não honrada à letra. Além da sessão do teste, a investigação de causa (`debug-1.md`, sete sessões) e a reentrada (`t912-2.md`) também rodaram o `agy` com a conta do dono. Foram desdobramentos do mesmo R12; decisão do dono (2026-12-08): aceitas como parte do teste. O app desktop não foi verificado (pendente por desenho).
- R14 Honrada. `docs/contrato.md` §5 lista os adapters `generic` e `antigravity` e o layout `dist/antigravity/` como experimentais (ADR-019); `contrato_test.go` passa no `go test` do QA rodada 3.
- R15 Honrada. README do adapter, CHANGELOG 1.1.0 e `docs/contrato.md` descrevem a mesma coisa (`README.md:103,105` também). O `docs/tutorial.html` não foi relido por este resumo; o PLAN registra que ele não lista adapters.
- R16 Honrada. QA rodada 3 APROVADA: `go test -count=1`, `go vet`, `gofmt`, `dh validate`, `dh build` duas vezes sem diferença em `dist/` e `agy plugin validate --strict`. Prova de clone limpo (clone raso local, por falta de espaço em `/tmp`): `dist/antigravity` com sha `a96eefde4866d21b…` e os 7 binários idênticos aos da árvore.
- R17 Honrada. `plugin.json` e CHANGELOG em 1.1.0, `.claude-plugin/marketplace.json` e `harness-manifest.json` alterados, e `defaultVersion` = 1.1.0 em `internal/build/build.go`, conferido pelo QA rodada 3.

**Evidência do R12 (teste real, 2026-12-07, `agy` 1.5.25).**

- Rodada 1 (`t912-1.md`): `agy plugin install` global. Sessão `agy --agent coordinator --model gemini-pro-orchestrator-neon` abriu com "Agente: Coordenador de desenvolvimento do Dev Harness (`coordinator`)"; a reserva `gemini-4-neon-high` também abriu. `plugin list`: "dev-harness (enabled, 1.1.0) 44 skills, 13 agents". Falhas: `invoke_subagent` devolveu `subagent "repo-scout" not found or not allowed to be invoked` (os 13 em "excluded due to context budget limits"); `grep_search`, `find_by_name`, `read_url_content` e `list_dir` não existem no `agy`. Veredito da época: CHANGES REQUESTED.
- Diagnóstico (`debug-1.md`, 7 sessões): descrições com `<example>` (cerca de 15,5k caracteres) estouram o orçamento de subagentes, e o plugin global perde para as ~350 skills globais do dono. Só a combinação de descrição de uma frase (cerca de 2,2k) e plugin de workspace deu 13 de 13 com despacho (s7); só uma das duas deu 0 ou 1 de 13 (s4, s5). Hipótese das skills globais: provável, não provada (não se testou `HOME` limpo).
- Correção: descrição curta no build, `tools` só com nomes existentes, instalação por cópia para `<projeto>/.agents/plugins/dev-harness`.
- Rodada 2 (`t912-2.md`), pacote copiado, sem `agy plugin install`, `agy plugin list` igual antes e depois, modelo `gemini-pro-orchestrator-neon` (reserva desnecessária), sessões com `cd <exemplo> && agy --agent coordinator --model gemini-pro-orchestrator-neon`:
  - 13 agentes disponíveis, sem nota de exclusão: PASSOU.
  - `coordinator` leu `hello T912b` com `read_file` e criou `out.txt` ("hello T912b ok", 15 bytes em disco) com `write_file`: PASSOU.
  - `invoke_subagent` despachou `repo-scout`, que devolveu o conteúdo de `nota.txt`: PASSOU.
  - `repo-scout`: "não há nenhuma ferramenta de despacho ... disponíveis: `read_file`, `send_message`, ..."; `repo-scout`, `reviewer` e `document-validator` leram com `read_file`: PASSOU.
  - Modelo de um subagente `inherit` e o `flash` do `repo-scout`: NÃO DETERMINADO (o `invoke_subagent` não devolve o modelo; os subagentes dizem não saber). O item 4 só anota.
  - Skill de comando `doctor`: listada, mas execução não observada nesta rodada (resolvido na rodada 3, abaixo).
- Rodada 3 (`t912-3.md`, 2026-12-07 22:18:52-03:00), pacote copiado, sem `agy plugin install`, modelo `gemini-pro-orchestrator-neon`, `--print` numa pasta de exemplo com `git init`: `agy --dangerously-skip-permissions --agent coordinator --model gemini-pro-orchestrator-neon --print-timeout 8m --print "/doctor Execute the skill doctor (dev-harness plugin) to the end, following its steps. Show for each step what you ran and the key output lines."`. Saída 0, cerca de 4 min. PASSOU: a skill executou, não só foi lida. Trechos: `dh harness-path --json` retornou `{"mode":"none","dir":"",...}`; `dh doctor` retornou `mode: none`, `dica: não há harness para este diretório: rode /dh:setup` e `status: aprovado`; inventário igual ao manifesto (13 agentes, 44 skills = 20 comandos + 24 skills, 7 perfis, 8 templates); relatório final nas seções da skill, sem alterar arquivo. O pacote não leva `dh`; a sessão o achou no PATH do dono (versão 1.0.1, o plugin é 1.1.0). Sem `dh` no PATH a skill pararia nos passos do `dh`, o que não foi testado.
- Limpeza: pastas de exemplo apagadas; nenhum processo `agy` ficou vivo. Ficam as conversas salvas pelo `agy`.

**Tickets.**

- T-911 (lane backend, `builder`, sonnet): gerar o pacote. Veredito: entregue no commit candidato da branch, com gate e prova de clone limpo fechados (R16). Evidência: `internal/build/antigravity.go`, `antigravity_test.go`, `internal/kit/validate.go`, `dist/antigravity/`, README do adapter.
- T-912 (lane teste de integração, `qa-verifier`, sonnet): teste real. Veredito: rodada 1 CHANGES REQUESTED (`t912-1.md`); rodada 2, depois da correção, passa nos itens 1 a 3 (`t912-2.md`), e a rodada 3 fecha o item 5 (`t912-3.md`); a causa foi isolada em `debug-1.md` (debugger, status confirmed para o mecanismo, hipótese para as skills globais).

**Docs.** `adapters/antigravity/README.md` (novo), `docs/contrato.md` §5, `CHANGELOG.md` (1.1.0), `README.md:103,105`, `docs/adr/ADR-019-adapter-antigravity.md` (novo, com a instalação por cópia e a tabela de `tools` corrigidas), este PRD, e os relatórios de revisão `PRD-036-adapter-antigravity.review.md` e `ADR-019-adapter-antigravity.review.md`. `AGENTS.md` fica igual; `docs/tutorial.html` não lista adapters (conferir de novo no PR).

**Fora de escopo.** Travas de memória e de commit (`dh hook`), travas de `gh` e de push, linha de status, app Antigravity desktop (a pergunta "o mesmo plugin carrega no app?" continua aberta), paridade com o Claude Code, execução nativa de skills no `agy` e o orçamento de skills globais do dono (limite documentado no README, sem solução no pacote).
