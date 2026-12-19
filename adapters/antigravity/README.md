# Adapter do Antigravity (`agy`)

> **Experimental**: gerado pelo `dh build`, sem travas de memória, de commit, do GitHub CLI nem de push, e com prova executada só em parte (T-912 do plano T-910). Pode mudar ou sair numa versão minor (ADR-017, ADR-019, PRD-036).

Carrega o kit no Antigravity CLI (`agy`, medido na 1.5.25). O pacote vem das mesmas fontes do pacote do Claude Code (`.agents/`, `.skills/`, `.commands/`, `templates/`, `profiles/`); ninguém o edita à mão.

## Gerar e instalar

```bash
go run ./cmd/dh build
agy plugin validate dist/antigravity/dev-harness
mkdir -p <projeto>/.agents/plugins
cp -r dist/antigravity/dev-harness <projeto>/.agents/plugins/dev-harness
```

O `validate` sai sem erro e sem aviso, com 14 agentes. Copie o pacote para o escopo de workspace do projeto (`<projeto>/.agents/plugins/dev-harness`) em vez de usar `agy plugin install`: no teste real o `agy` carregou os agentes só por esse caminho, porque o escopo de workspace vale antes do global, e o global os despejou. Para tirar o plugin, apague a pasta.

## Sessão principal

O Coordenador é o agente da sessão principal:

```bash
agy --agent coordinator --model gemini-pro-orchestrator-neon
```

Se esse modelo não estiver disponível na conta, use `--model gemini-4-neon-high`. Os especialistas rodam com o modelo da sessão (`model: inherit`); só o `repo-scout` e o `docs-guide` usam `flash`.

## O que o pacote tem

| Fonte | No pacote | Observação |
| --- | --- | --- |
| `.agents/<id>.md` | `agents/<id>.md` | `model` traduzido (`sonnet` e `opus` viram `inherit`, `haiku` vira `flash`); `tools` traduzido para os nomes do `agy`; `description` reduzida à primeira frase, sem o bloco de exemplos (o `agy` põe todas as descrições no prompt da sessão). |
| `.skills/<id>/` | `skills/<id>/` | Mesmo nome e mesmo texto, salvo `/dh:<comando>` que vira `/dh-<comando>` (ver a linha dos comandos). Cada `SKILL.md` fica com até 24000 bytes, o limite do `agy`. |
| `.commands/<id>.md` | `skills/dh-<id>/SKILL.md` | O `agy` não tem comandos de plugin; cada um dos 20 comandos vira a skill `dh-<id>` (o `name:` também é `dh-<id>`), que você chama por `/dh-<id>`. Um `dh-<id>` que já exista como skill das fontes derruba o build. As 24 skills do kit mantêm o nome. |
| `templates/`, `profiles/` | iguais | Cópia, salvo a mesma troca de `/dh:<comando>` por `/dh-<comando>`. |
| texto de todo o pacote | idem | Só quando `<comando>` é um dos 20 comandos; a forma `/dh:` sem comando conhecido fica como está. |
| gerado | `plugin.json`, `harness-manifest.json`, `GENERATED.txt` | `runtime.primary` do manifesto é `antigravity`. |

Não há `hooks.json`, mod, `.claude-plugin/` nem `bin/` no pacote.

## Travas e tools

- **Trava de despacho**: só o `coordinator` lista `invoke_subagent` em `tools`; nenhum outro agente do pacote o lista. A trava vem da configuração do `agy`, não de um mod (substitui aqui a trava de runtime do RISK-001).
- **Tabela de `tools`** (só nomes confirmados no `agy` 1.5.25): `Read` vira `read_file` e `SendMessage` vira `send_message`; `Skill`, `Grep`, `Glob`, `WebFetch`, `LSP`, `ToolSearch` e `Monitor` são omitidos, porque o `agy` não tem equivalente confirmado. O `coordinator` recebe `invoke_subagent`, `run_command`, `read_file`, `write_file`, `edit_file`, `send_message`, `update_steps` e `search_web`. Os leitores (`repo-scout`, `reviewer`, `document-validator`) ficam só com `read_file` e `send_message`: somente leitura e, nesta versão, sem busca. O `tester` fica só com `read_file`, porque `Write` e as ferramentas `mcp__*` não têm equivalente: sem o navegador do Playwright MCP, todo fluxo sai `not-run`. Os outros nove agentes saem sem `tools`.

## O que não cobre, em relação ao adapter `claude-code`

Sem hooks nem mod, nada disto existe aqui; as regras valem só em prosa:

- **Trava dos registros**: nada impede um subagente de editar `MEMORY.md`, `EPOCHAL.md`, `RISKS.md` ou `FACTS.md`.
- **Trava do commit**: nada recusa um `git commit` ou uma PR com marca de IA, nem um commit depois de edição sem o gate verde.
- **Trava de escrita remota**: um especialista pode rodar o GitHub CLI de escrita e `git push`; só a regra em prosa o proíbe.
- **Aviso de escrita grande, instantâneos de sessão e linha de status dos subagentes**.
- **Harness dir na sessão**: o modo e a pasta não entram no prompt; resolva à mão com `dh harness-path --json`.
- **Trava da conferência cega** (ADR-021): o pacote não traz `hooks.json`, então nada congela o `ANTES` no despacho do `builder` nem confere o ponteiro no despacho do `qa-verifier`. O selo é graduado (decisão 8): `verificado (garantia: conferência do dh; origem do pedido declarada)` só quando o `qa-verifier` tem shell e rodou `dh pacote-cego conferir`; sem `dh` ou sem shell, `não rodada`. Um hook `PreToolUse` em `invoke_subagent` que chame o `conferir` é proposta do cartão 457, não provada.

Travas de memória e de commit, se vierem, serão hooks de comando que chamam o `dh` (ADR-019), em outro ADR.

## O `dh` fora do pacote

O pacote não leva o binário `dh` (cerca de 19 MB por cópia no git). Use o `dh` do PATH, ou o do pacote do Claude Code: `dist/claude-code/dev-harness/bin/dh` num clone do kit (gere com `go run ./cmd/dh build`). Os comandos que rodam o `dh` (`/dh-doctor`, `harness-path`, `config`, `memory`, `facts`) precisam de um dos dois.

## Prova

Gerar e validar (`go run ./cmd/dh build`, `agy plugin validate dist/antigravity/dev-harness`) está provado. O teste real no `agy` (T-912) motivou as mudanças de instalação, `description` e `tools` acima; o relatório dele fica no harness dir da tarefa. O app Antigravity (desktop) não foi verificado.
