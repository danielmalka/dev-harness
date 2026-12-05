# Adapter genérico

> **Experimental**: sem trava de runtime; as regras ficam só em prosa. Não tem paridade com o adapter `claude-code` nem prova executada. Pode mudar ou sair numa versão minor (ADR-017).

Como usar este kit com um runtime de IA que não é o Claude Code. Não há integração nativa. Não anuncie uma. O `dh build` gera só o pacote do Claude Code; para este adapter não gera nada.

## O que não cobre, em relação ao adapter `claude-code`

As travas abaixo vivem no mod do plugin (`adapters/claude-code/plugin/hooks/`) e só rodam dentro do Claude Code. Aqui nenhuma delas existe.

- **Trava de despacho**: só o Coordenador despacha agentes; um especialista que tenta despachar outro é recusado (RISK-001). Aqui é regra em prosa.
- **Trava dos registros**: um subagente não escreve `MEMORY.md`, `EPOCHAL.md`, `RISKS.md` nem `FACTS.md` (só o curador do `FACTS.md`, com modelo `sonnet` ou mais forte); a sessão principal recebe um aviso ao escrever neles.
- **Trava do commit**: recusa o commit ou PR que menciona IA, o commit com arquivo editado depois do último gate verde da sessão e o commit com deriva entre os tickets e o PRD.
- **Trava do `gh` e do `git push`**: um especialista do kit não roda escrita do `gh` nem `git push`; um clone ou download remoto pede o ok do dono.
- **Curador do `FACTS.md`**: roda com `sonnet` ou mais forte e sem shell.
- **Harness dir na sessão**: o Claude Code recebe em cada prompt o modo (`repo`, `global` ou `none`) e a pasta do harness, resolvidos pelo `dh harness-path`. Aqui a pessoa resolve à mão (abaixo).
- **Instantâneos de sessão** em `<home>/sessions/` e a linha de status dos subagentes (`dh snapshot subagents`).
- **Onde achar o `dh`**: ele só existe no pacote do Claude Code, em `dist/claude-code/dev-harness/bin/` (num clone do kit) ou na pasta do plugin instalado; o adapter generic não traz binário.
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

Rode estes comandos à mão no lugar do que o mod faz. Use o `dh` do pacote do Claude Code (acima). A trava de despacho, a do commit e a do `gh` não têm comando: viram regra em prosa e conferência depois.

| No Claude Code (mod) | À mão, aqui |
| --- | --- |
| A sessão recebe o modo e a pasta do harness | `dh harness-path --json [pasta]`: campos `mode` e `dir` (`none` pede `/dh:setup` ou `dh link`) |
| O projeto entra no registro global | `dh link [nome] [pasta]` |
| Escrita segura do `MEMORY.md` e do `FACTS.md` | antes de ler, `dh memory hash [--file MEMORY.md\|FACTS.md] [pasta]`; para gravar, `dh memory write --expect <hash> [--file …] --from <arquivo> [pasta]`. Saída 3: o arquivo mudou desde a leitura e nada foi gravado; releia e refaça |
| Conferência do `FACTS.md` | `dh facts check [pasta]`: `ok <n> fatos <m> candidatos` ou `absent`, e a linha `sha` |
| Trava do commit | antes de cada commit, rode o gate do projeto (os `commands` de `test`, `lint` e afins do `project.yaml`), confira que a mensagem não menciona IA e que os tickets batem com o PRD |
| Trava do `gh`, do `git push` e de despacho | só a sessão principal faz escrita no GitHub, push e despacho; confira os arquivos escritos pelos especialistas |
