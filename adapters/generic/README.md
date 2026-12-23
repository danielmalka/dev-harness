# Adapter genérico

> **Experimental**: sem trava de runtime; as regras ficam só em prosa. Não tem paridade com o adapter `claude-code` nem prova executada. Pode mudar ou sair numa versão minor (ADR-017).

Como usar este kit com um runtime de IA que não é o Claude Code. Não há integração nativa. Não anuncie uma. O `dh build` gera os pacotes do Claude Code e do Antigravity (este com o adapter `antigravity`); para este adapter não gera nada.

## O que não cobre, em relação ao adapter `claude-code`

No adapter `claude-code`, o mod do plugin (`adapters/claude-code/plugin/hooks/`) roda as travas e os avisos abaixo, só dentro do Claude Code; o `settings.json` do plugin liga a linha de status dos subagentes. Aqui nada disso existe, e o pacote do Claude Code é o único que traz o `dh`.

- **Trava de despacho**: um agente despachado que tenta despachar outro é recusado; só a sessão principal (o Coordenador) despacha (RISK-001). Aqui é regra em prosa.
- **Trava dos registros**: um subagente que usa Edit ou Write em `MEMORY.md`, `EPOCHAL.md`, `RISKS.md` ou `FACTS.md` do harness dir é recusado; a exceção é o curador do `FACTS.md`, com modelo `sonnet` ou mais forte. Escrita por Bash ou NotebookEdit não passa por essa trava.
- **Aviso de escrita grande**: a sessão principal recebe um aviso, sem recusa, ao fazer um Edit de mais de 5 linhas ou um Write de arquivo novo ou de mais de 5 linhas fora do harness dir (PRD-025).
- **Trava do commit**, nos comandos do Bash: recusa `git commit`, `gh pr create`, `gh pr edit` e `gh release create` quando o texto traz uma destas marcas, sem diferença de maiúsculas: `Co-authored-by: Claude` (com espaços ou não depois dos dois-pontos), `Generated with Claude` ou `Generated with [Claude`, o emoji 🤖, `anthropic.com` ou `Claude Code` como palavras; outra marca, como o `Co-authored-by` de outro assistente, passa; recusa o `git commit` quando houve Edit, Write ou NotebookEdit fora do harness dir depois do último gate que passou na sessão, e quando os tickets divergem do status do PRD.
- **Trava do `gh` e do `git push`**: um especialista do kit (`dh:*`, menos o `dh:release-manager`) não roda `gh` além das leituras simples nem `git push` e outros verbos do git que publicam, no Bash, no Monitor e no PowerShell. Um clone ou download remoto pede o ok do dono, para qualquer agente e para a sessão principal.
- **Curador do `FACTS.md`**: o despacho que não pede `sonnet` ou mais forte roda com `sonnet`, e o curador não roda comandos.
- **Harness dir na sessão**: o prompt do Claude Code recebe o modo (`repo`, `global` ou `none`) e a pasta do harness, resolvidos pelo `dh harness-path`; se o `dh` falha, nada é acrescentado. Aqui a pessoa resolve à mão (abaixo).
- **Instantâneos de sessão** em `<home>/sessions/`, gravados pelo mod, e os subagentes, registrados no mesmo instantâneo pelo mod. O `dh snapshot subagents` segue como subcomando interno, que o Claude Code não chama mais desde a 2.1.323.
- **O `dh`**: ele só existe no pacote do Claude Code, em `dist/claude-code/dev-harness/bin/` (num clone do kit) ou na pasta do plugin instalado; o adapter generic não traz binário.
- **Prova**: a condição de conclusão do fim deste arquivo nunca foi registrada como cumprida.

## O que é transferido

| Ativo | Como carregar |
| --- | --- |
| `.agents/coordinator.md` | Instruções de sistema da sessão principal. |
| Outros arquivos de `.agents/` | Prompts de especialista. Cole ou anexe um papel por tarefa delegada. Passe a família do modelo como pedido; o runtime pode ignorá-la. |
| `.skills/<id>/SKILL.md` | Procedimento a carregar quando esse trabalho começar. Siga os links relativos dentro da pasta da skill. |
| `.commands/<id>.md` | Receita voltada ao usuário. Digite os passos; não há menu de comandos de barra. |
| `templates/` | Copie para o `.harness/` do consumidor quando a configuração estiver autorizada. |
| `profiles/` | Mesmas regras de correspondência do Claude. |

## O que não é transferido

- Os nomes de comando `/dh:*`.
- `--plugin-dir` e `plugin.json`.
- As famílias de `model` do Claude como garantia de qual modelo vai rodar.
- A ferramenta Agent. Turnos sequenciais de especialista substituem o despacho paralelo. Mantenha o Coordenador como o único a escrever em MEMORY, EPOCHAL e RISKS.
- Listas de permissão de ferramentas no frontmatter, a menos que o outro runtime tenha um equivalente.

## Sessão manual

1. Abra o projeto consumidor.
2. Carregue `coordinator.md` como as instruções principais.
3. Rode os passos de diagnóstico em `.skills/project-onboarding/SKILL.md`. Rode também `bin/dh doctor` a partir do pacote do Claude Code (o binário `dh` não precisa de interpretador).
4. Para cada tarefa, siga o arquivo de comando correspondente, depois a skill que ele nomeia, depois o agente especialista que ele nomeia.
5. Registre como instruções os limites que o runtime não consegue impor (revisão somente leitura, sem Bash para revisores) e confira os arquivos escritos depois.

Condição de conclusão: uma fatia de fixture (`evals/fixtures/slice-01`) concluída com evidência, com toda limitação do runtime hospedeiro declarada no handoff. Não afirme paridade de funcionalidades com o Claude Code.

## Travas manuais com o `dh`

Rode estes comandos à mão no lugar do que o mod, o Coordenador e os comandos `/dh:*` fazem no adapter `claude-code`. Use o `dh` do pacote do Claude Code (acima). A trava de despacho, a do commit e a do `gh` não têm comando: viram regra em prosa e conferência depois.

| No adapter `claude-code` | À mão, aqui |
| --- | --- |
| A sessão recebe o modo e a pasta do harness | `dh harness-path --json [pasta]`: campos `mode` e `dir` (`none` pede `/dh:setup` ou `dh link`) |
| O projeto entra no registro global | `dh link [nome] [pasta]` |
| Escrita segura do `MEMORY.md` e do `FACTS.md` | antes de ler, `dh memory hash [--file MEMORY.md\|FACTS.md] [pasta]`; para gravar, `dh memory write --expect <hash> [--file …] --from <arquivo> [pasta]`. Saída 3: o arquivo mudou desde a leitura e nada foi gravado; releia e refaça |
| Conferência do `FACTS.md` | `dh facts check [pasta]`: `ok <n> fatos <m> candidatos` ou `absent`, e a linha `sha` |
| Trava do commit | antes de cada commit, rode o gate do projeto (os `commands` de `test`, `lint` e afins do `project.yaml`), confira, só se o dono ligou `dh config set ai_mention_guard on` (padrão `off`), que a mensagem não menciona IA, e que os tickets batem com o PRD |
| Trava do `gh`, do `git push` e de despacho | só a sessão principal despacha; escrita no GitHub e push ficam com a sessão principal (no `claude-code`, também com o `release-manager`); confira os arquivos escritos pelos especialistas |
