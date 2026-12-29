# ADR-005 · Trava de runtime por mod do plugin

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-10-05 |
| Decisor | Daniel Lemos (dono) |
| Origem | PRD-011; RISK-001 (subagente ignorou `disallowedTools` e despachou outro agente) |
| Reversibilidade | barata, mas ver ADR-006: o `runtime-guard.ts` é encadeado por `panel.ts`, então reverter exige tirar o import e o encadeamento de lá |
| Alterado por | ADR-006 (composição em `panel.ts`; `runtime-guard.ts` não é mais declarado em `modules`); ADR-007 (a trava casa também `<home>/projects/*/`); PRD-027 (exceção estreita para `gh` de escrita e `git push`, ver Emenda de 2026-10-21) |

## 1. Contexto

- Pergunta: como impedir que um subagente despache agentes ou escreva `MEMORY.md`, `EPOCHAL.md` e `RISKS.md`, se até aqui a regra só existe em prosa.
- Fato: `disallowedTools` no frontmatter não foi imposto pelo runtime (RISK-001, 2026-09-21).
- Fato: o Claude Code oferece mods em plugins (hooks de função em TypeScript, API de acesso antecipado) que interceptam `agent.spawn` e `tool.call`.

## 2. Decisão

- Escolhida: um mod no plugin (`hooks/runtime-guard.ts`, declarado em `modules` no `hooks.json`) com duas travas. `agent.spawn` é negado quando há `parentAgentId` (só o Coordenador despacha). `tool.call` de `Write` e `Edit` é negado quando há `agentId` e o alvo termina em `.harness/MEMORY.md`, `EPOCHAL.md` ou `RISKS.md`.
- Falha aberta: erro no mod libera a chamada; a prosa dos agentes continua como segunda camada.
- Os hooks clássicos (`dh snapshot event`) ficam intactos.
- Descartada: voltar a `disallowedTools` (não imposto) e travar `Bash` por análise de comando (frágil, falso positivo).

## 3. Consequências

- Só vale no Claude Code. Em outros runtimes continua a prosa.
- Lacuna conhecida: escrita por `Bash` (redirect, `sed -i`) não é bloqueada.
- A API de mods é de acesso antecipado e pode mudar entre versões do Claude Code: rodar `claude plugin test` a cada release.
- Primeiro artefato de runtime que não é Go. Ele roda no motor do Claude Code, não como script nosso; o ADR-001 continua valendo para os scripts do kit (`dh`).

## 4. Revisar quando

- A API de mods mudar ou sair do acesso antecipado.
- Aparecer escrita em `.harness/` por `Bash` de subagente (então avaliar travar `tool.call` de `Bash`).
- O kit ganhar adaptador para outro runtime.

## Emenda de 2026-10-21 (PRD-027)

- Exceção estreita à frase "travar `Bash` por análise de comando" da seção 2: o mod nega `tool.call` de `Bash`, `Monitor` e `PowerShell` (qualquer ferramenta que receba um comando de shell) quando há `agentId`, o tipo do subagente tem prefixo `dh:` e não é `dh:release-manager` (ou não consta do mapa de tipos: falha fechada), e o comando cita `gh`, ou `git` com uma palavra de escrita (`push`, `send-pack`, `subtree`, `p4`, `svn`, `dcommit`, `alias`; o `git` também casa antes de `-`, ver a emenda de 2026-10-22). Passa só (a) uma leitura `gh` simples da lista do PRD-027 §2.2, sem metacaractere de shell, ou (b) um `grep`, `egrep` ou `fgrep` simples, sem `; | & $ ( ) < >`, crase ou quebra de linha. Todo o resto é negado, e a mensagem manda usar a ferramenta Grep. Não há parser: nenhuma divisão, recursão ou limite de tamanho. Sessão principal, `dh:release-manager` e subagentes de outros plugins não são afetados. Erro dentro da trava libera a chamada. Em `PowerShell`, o texto de busca também perde o acento grave, e todo comando disparado é negado.
- Falsos positivos aceitos (PRD-027 §2.3): comando composto que cita `gh` (`cd x && gh pr view 1`; rode a leitura sozinha), leitura `gh` com aspas ou outros caracteres especiais (`gh pr view 1 --jq '.x'`), `git` que cita uma palavra de escrita (`git log --grep=push`), busca que não é grep e cita `gh` ou palavra de escrita (`rg 'git push'`), caminho com parte `gh` (`ls ~/.config/gh`), e, em geral, todo comando disparado fora dos dois casos, mesmo inofensivo (`echo gh`), inclusive todo `gh` em `PowerShell`.
- Motivo: em `/dh:review pr <n>` o `qa-verifier` lê texto de PR de terceiro, tem `Bash` e a credencial do `gh`, e a sessão roda em modo bypass; a proibição só em prosa não bastava (S3 residual do PRD-026).
- Melhor esforço, por análise de texto. Contornos conhecidos, aceitos e não corrigidos (PRD-027 §2.4): apelidos e funções de shell definidos antes; nome de comando montado em tempo de execução (variáveis, `eval`, truques de string que não deixam a palavra `gh` ou `git`); script gravado em disco e executado, inclusive por ferramenta de build (`make push`); outros interpretadores (`python -c`, `node -e`) e texto enviado a um deles; alias do git gravado na configuração por uma chamada anterior; `curl` com token; ferramentas MCP do GitHub; subagente que não é do kit; processos filhos de uma CLI externa. A prosa dos agentes continua como segunda camada. Sandbox de SO fica fora do escopo.
- Emenda de 2026-10-22 (PRD-027, emendas 6 a 8, após as revisões de segurança 5 a 7): o gatilho é avaliado sobre o texto do comando em minúsculas. Em `Bash`, o gatilho vale se um de dois textos disparar: A tira todo `\`, `'` e `"`; B troca cada par `\\` por `/` e tira o resto. A exceção de leitura `gh` só vale se nenhum texto disparou em `git`. Hipótese não verificada: `GH_ENTERPRISE_TOKEN` pode ir a outro host por `-R HOST/OWNER/REPO`, argumento `HOST/OWNER/REPO` ou URL completa nos grupos de leitura fora de `gh api`. Em `PowerShell`, todo `\` vira `/` e `'`, `"` e acento grave saem. A palavra `git` termina antes de `-`, então `git-<nome>` com palavra de escrita dispara (`git-lfs push`), e saem da lista as formas com traço (`git-push`, `git-send-pack`, `git-subtree`, `git-p4`, `git-svn`). A palavra `gh` mantém a fronteira: `gh-pages` não dispara. `gh api` perde `--hostname`, e um `gh api` com algum token que contém `://` não é leitura. Falso positivo aceito: leitura `gh` com o nome do binário em maiúscula (`GH pr view 1`) é negada. Desvio aceito (emenda 8, decisão do dono): barra invertida seguida de quebra de linha dentro do nome do comando passa sem disparar.
- Emenda de 2026-12-05 (PRD-027, emenda 9; cartão 368 na 0.62.0 e cartão 371 A1 na 0.63.0, decisão do dono): a leitura `gh` simples passa a aceitar aspas no valor de `--jq`/`-q` e um `-H 'Accept: …'` (0.62.0) e, na 0.63.0, `cd <dir> &&` no início, o endpoint do `gh api` entre aspas, `-X GET`/`--method GET` e pipe para os filtros de leitura `head`, `tail`, `jq`, `wc`, `grep`, `sort`, `uniq` e `cut`, sem opção longa. Deixam de ser falsos positivos `cd x && gh pr view 1` e `gh pr view 1 --jq '.x'`. A negação de escrita e os contornos aceitos do PRD-027 §2.4 não mudam.
- Fonte: PRD-027 (`docs/prd/PRD-027-gh-write-guard.md`). Os demais itens da decisão (Write/Edit em `.harness/`, `agent.spawn`) não mudam.

## Emenda de 2026-12-19 (PRD-042, emenda 1.25.0; SEC-042)

- Três travas novas sobre o subagente `dh:tester`, identificado pelo mapa agentId para tipo que o mod já mantém (`agentTypes` do `panel.ts`; funções puras em `hooks/lib/tester-guard.ts`). Motivo: o `tester` lê texto de página web, que pode trazer injeção de prompt, e tem `Write` e a navegação do Playwright MCP.
- Trava de escrita (`tool.call` de `Write` e `Edit`): nega o que, pelo caminho real, não fica em `<harness dir>/tasks/<um segmento>/evidence/<algo>`. O caminho real vem de `$.fs.stat(p, { resolve: true }).realPath` no ancestral existente mais próximo (arquivo novo passa); `..`, `~` e caminho relativo ao cwd são resolvidos antes, e a comparação é por segmentos de caminho, nunca por prefixo de texto. Caminho que não se consegue situar é negado. A mesma regra vale, em `tool.call` (sem matcher), para o `filename` (ou `path`) de qualquer ferramenta `mcp__playwright__*` do `tester`, que o servidor MCP grava por conta própria (`browser_take_screenshot`, `browser_snapshot`, `browser_console_messages`): só caminho absoluto literal dentro de `evidence/` (`/...` ou letra de drive); caminho relativo e `~` no início são negados (o servidor não expande `~`), porque o servidor resolve o relativo contra um cwd que o hook não conhece. No POSIX a barra invertida é caractere comum (`evidence\a.md` não é filho de `evidence/`), e o tipo do agente é comparado sem diferenciar caixa.
- Trava de navegação (o `ask` em `tool.check`, o mesmo mecanismo do ask de clone; os `deny`, em `tool.call`, para não sumirem se o `tool.check` não disparar): em ferramenta `mcp__playwright__*` com `url`, `http`/`https` de `localhost`, `127.0.0.0/8` e `[::1]` (host pelo parser `URL`, depois do userinfo) segue o motor; outro host vira `ask` com o `href` normalizado pelo parser (cortado em 200 caracteres, com `(+N caracteres)`; crase e caractere de controle escapados) e o host na mensagem; esquema que não é http(s) e URL que não dá para analisar viram `deny`. Um `deny` que o motor já deu fica.
- `tool.call` e `tool.check` se cobrem: o `tool.call` achata a entrada no evento, e uma chave `tool` ou `agentId` dentro da entrada pode sobrescrever o campo do motor e fazer a trava pular (hipótese, não provada); por isso o `tool.check`, onde a entrada vem aninhada em `input` e `agentId` vem do motor, repete o `deny` de `filename`/`path` e de `url` e o da trava de escrita do `Write`/`Edit` nativo, sobre o `file_path` aninhado (e só ele pergunta); a cobertura mútua vale, portanto, para o Playwright e para `Write`/`Edit`. Não provado contra o motor real: se o achatamento sobrescreve de fato, se o `tool.check` dispara para a ferramenta MCP em `bypassPermissions` e para o `Write` nativo de subagente (em `acceptEdits` e `bypassPermissions`) (conferência manual, Aceite 11). A trava de `Skill` (o `tester` só carrega `ui-verification`, que sem ela um skill com `context: fork` abriria subagente de outro tipo fora da trava) nega em `tool.call` e em `tool.check` qualquer outro nome, lendo `skill` e `name`; o nome do campo no motor real não está provado. Valor que não é texto vira mensagem constante (nunca `String()`).
- Falha aberta (convenção do mod): erro dentro da trava libera a chamada, exceto na chamada de um `tester` (`mcp__playwright__*`, `Write` e `Edit`, em `tool.call` e em `tool.check`), que falha fechada (erro ao julgar = `deny`; o `tester` só escreve em `evidence/` e a chamada não pôde ser verificada); tipo de agente desconhecido não é `tester`. As outras categorias, a sessão principal e o curador não mudam.
- Limites aceitos: (P1) se o mapa agentId para tipo se perde (recarga do mod), a trava fica inativa até o próximo despacho do `tester`, e um `tester` que já está rodando continua sem trava até terminar; (P5) um nome que resolve para loopback pergunta (falso positivo aceito) e `0.0.0.0` pergunta; (P6) redirecionamento, clique e formulário dentro da página não passam pelo hook, só a chamada da ferramenta; a pergunta na navegação NÃO protege a saída de dados por digitação (`browser_type`, `browser_fill_form`), o envio de formulário nem o redirecionamento, e o `Read` do `tester` não tem trava de caminho (uma página que o induza pode fazê-lo ler segredo local): risco aceito pelo dono em 2026-12-19, sem trava de `Read`; (P7) o `tester` escreve em `evidence/` de qualquer tarefa e pode forjar o relatório de outra (limite aceito); um link pendente (destino inexistente) dentro de `evidence/` não é visto como link, mas o `tester` não tem como criá-lo. O `ask` do hook em `bypassPermissions` não está provado: há só a evidência de 2026-12-19 do ask de clone visível em subagente; a conferência com a ferramenta MCP real é um aceite manual.
- Portabilidade: as três travas (escrita, navegação e skill) valem só no Claude Code. No OpenCode e no Antigravity o `tester` segue só pela prosa de `.agents/tester.md` (no Antigravity ele nem tem `Write` nem `mcp__*`).
- Fonte: PRD-042 (emenda 1.25.0). Os demais itens da decisão não mudam.

## Emenda de 2026-12-24 (KIT-E5)

- O agente `release-manager` saiu do kit; com ele acaba a exceção da emenda do PRD-027 para `dh:release-manager`. A trava vale para todo subagente `dh:*`, sem exceção (e continua falhando fechada com tipo desconhecido); a sessão principal e os subagentes de fora do kit passam, como antes. O texto acima fica como registro do que valeu até a v2.3.0.

## Emenda (2026-12-26, 2.4.5)

A negação de `agent.spawn` feito por subagente ("só o Coordenador despacha") saiu do mod; a regra vale como instrução em texto. Um curador do `FACTS.md` só é reconhecido em despacho da sessão principal. A negação de `gh` de escrita e `git push` por subagente (PRD-027) virou pergunta (`ask`), e a do shell do curador saiu. A trava de escrita dos registros continua. Decisão do dono, exceção ao congelamento.

## Emenda (2026-12-29, 2.4.8)

O mod deixou de perguntar sobre `gh` de escrita, `git push` e clone ou download remoto; valem como instrução em texto. Ficam a pergunta de menção a IA (opt-in), a trava de escrita dos registros e as travas do `tester`. Decisão do dono, exceção ao congelamento.
