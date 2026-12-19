# PRD-042 · Papel `tester`: teste em tela com prints, sob pedido

| Campo | Valor |
|---|---|
| Status | entregue em 1.24.0 |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-19 / 2026-12-19 |
| Tickets | PRD-042-A (papel `tester` e contagem 14, 1.24.0); PRD-042-TA (teste de prosa do `tester`) |
| Origem | cartão Vikunja #114 (etapa 9 do vídeo); decisões do dono de 2026-12-19 |
| Depende de | ADR-017 (contrato 1.0: agente novo é minor), ADR-011 (pt-BR), PRD-040 (`<global>`, `tasks/<id>/evidence/`) |
| Relacionados | PRD-041 (`dh abrir`) chama este papel depois; `ui-verification`; `/dh:verify` |

Termos: **fluxo** é uma sequência de ações de uma pessoa na tela, com resultado observável. **Playwright MCP** é o servidor MCP `@playwright/mcp`. **Evidência** é a pasta `<harness dir>/tasks/<id>/evidence/`.

## 1. Problema

O dono quer o teste em tela depois do desenvolvimento, com prints, como a etapa 9 do vídeo. Hoje o `qa-verifier` carrega a `ui-verification`, mas ela só descreve o procedimento e proíbe instalar navegador (`.skills/ui-verification/SKILL.md:38,45`). Nenhum papel é dono do teste no navegador, e `/dh:verify` não o separa da checagem de código.

Fatos lidos em 2026-12-19 (dado do scout e do cartão):

- Spike de 2026-12-16 passou: o Playwright MCP no WSL abre o próprio Chromium com janela pelo WSLg, com `npx @playwright/mcp@latest --browser chromium --port 8931 --user-data-dir <perfil> --output-dir <pasta>`. Sem `--browser chromium` falha. Navegar, clicar pelo `target` do snapshot e tirar print funcionaram; o dono viu a janela.
- O kit tem 13 agentes. Um agente novo quebra `MinAgents=13` (`internal/kit/validate.go:19-21`), `internal/kit/validate_test.go:460` e `internal/build/antigravity_test.go:92`.

Hipóteses (não verificadas):

- O `target` do snapshot é estável entre duas chamadas seguidas na mesma página. Seria falsa se o clique falhar por `target` obsoleto; o `tester` então registra `failed` ou `not-run` com o motivo, sem adivinhar.
- A lista de ferramentas MCP do host é visível ao Coordenador por busca de ferramenta. Seria falsa em host sem busca; o `doctor` então imprime `playwright-mcp: não observável`.

## 2. Solução

Agente novo `tester` (14º). Ele gera a lista de fluxos a partir do aceite ou do PRD, executa cada fluxo no navegador pelo Playwright MCP, salva prints e devolve `passed`, `failed` ou `not-run` por fluxo.

- Tela: sim, é um papel que opera a tela de projetos consumidores. O kit em si não ganha tela.
- Mock: não se aplica: o papel é texto do kit, sem interface nova.
- Referências: Playwright MCP (`@playwright/mcp`), spike do dono de 2026-12-16, comportamento aproveitado: navegar, clicar pelo `target` e imprimir; licença e sha: a conferir pelo planejador. Diferença: sem instalar nem declarar o MCP no kit.

### Comportamento

- O Coordenador despacha o `tester` só a pedido do dono ou quando a tarefa marca tela. Nunca por padrão, porque custa muito token.
- `/dh:verify` ganha o ramo "tela": depois do `qa-verifier`, o Coordenador despacha o `tester` quando o dono pede ou a tarefa marca tela.
- O `tester` carrega a skill `ui-verification` e devolve o relatório no Formato de saída dela, mais o relatório por fluxo.
- O `dh doctor` (texto do `.commands/doctor.md`, como a detecção de mídia da 1.21.0) mostra se o Playwright MCP existe e, quando não existe, imprime o comando de registro do spike.
- Sem Playwright MCP, o `tester` marca todo fluxo `not-run` com o motivo e não instala nada.

### Aceite (lista fechada)

1. Quando `dh validate` roda depois da entrega, então o kit lista 14 agentes e `MinAgents`, `validate_test.go` e `antigravity_test.go` refletem 14. [requirement]
2. Quando o Coordenador despacha o `tester` com PRD ou aceite, então o relatório traz uma linha por fluxo com `passed`, `failed` ou `not-run` e o motivo de cada `failed` e `not-run`. [requirement]
3. Quando um fluxo roda, então há ao menos um print por fluxo em `tasks/<id>/evidence/`, citado por caminho relativo no relatório. [requirement]
4. Quando o Playwright MCP não existe no host, então todo fluxo vem `not-run` com o motivo "sem Playwright MCP" e nenhum comando de instalação roda. [requirement]
5. Quando a tarefa não marca tela e o dono não pediu, então o `/dh:verify` não despacha o `tester`. [requirement]
6. Quando `/dh:doctor` roda sem o Playwright MCP, então o relatório traz `playwright-mcp: ausente` e o comando de registro; com o MCP, `presente`; se o host não expõe a lista de ferramentas MCP, `não observável`. O doctor não escreve arquivo. [requirement]
7. Quando o `tester` termina, então só `tasks/<id>/evidence/` mudou no disco do repositório e do harness dir. [requirement]
8. Quando o fluxo exige estado que o `tester` não alcança (login, dado), então o fluxo vem `not-run` com o motivo, nunca `passed`. [requirement]
9. Quando `grep -rn "\.mcp\.json" .agents .skills .commands templates` roda, então não acha criação de `.mcp.json` pelo kit. [requirement]
10. Quando a entrega fecha, então `dh build` não gera diferença em `dist/` e `README.md`, `docs/tutorial.html`, `docs/contrato.md` e o glossário citam o `tester`. [requirement]
11. Quando o `tester` roda numa tarefa real com UI cujo aceite tem ao menos 3 fluxos, então ele executa ao menos 3 fluxos no navegador, salva os prints em `tasks/<id>/evidence/` e entrega o relatório. `prova:` execução manual registrada; não há chave de gate. [requirement]

## 3. Regras

- R1 O `tester` deve ser o 14º agente. Sua `tools:` é uma lista explícita: `Skill`, `Read`, `ToolSearch`, `Write` e as 14 ferramentas `mcp__playwright__browser_navigate`, `_snapshot`, `_click`, `_type`, `_fill_form`, `_press_key`, `_select_option`, `_hover`, `_wait_for`, `_take_screenshot`, `_resize`, `_navigate_back`, `_handle_dialog` e `_console_messages`. Ele não deve ter `Bash`, `Edit`, `Agent`, `NotebookEdit`, `Grep`, `Glob`, o prefixo `mcp__playwright`, `browser_evaluate`, `browser_run_code_unsafe` nem `browser_file_upload` (emenda 1.25.0).
- R2 O `tester` não deve escrever fora de `tasks/<id>/evidence/` (caminho de `dh harness-path --json`, campo `harness`). No Claude Code o mod nega `Write` e `Edit` do `tester` fora dessa pasta, pelo caminho real (emenda 1.25.0); fora dele a regra é só instrução. Prints e o relatório `tester-report.md` ficam lá. O `--output-dir` do MCP é `<harness dir>/tasks` e o `tester` grava o print com `filename` absoluto em `tasks/<id>/evidence/`; ele não copia nada.
- R3 O `tester` não deve escrever código, teste, fixture nem registro (`MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `FACTS.md`). Ele devolve ao Coordenador memória proposta e incidente.
- R4 O kit não deve instalar nem declarar MCP: nenhum `.mcp.json`, nenhuma chave de MCP em manifesto, nenhum `npx` rodado pelo kit (portabilidade para OpenCode e Antigravity).
- R5 Quando falta Playwright MCP, então o `tester` deve devolver `not-run` por fluxo e não deve instalar navegador, driver nem pacote.
- R6 O `tester` deve rodar sob pedido do dono ou quando a tarefa marca tela, e nunca por padrão. `/dh:verify` e o `coordinator.md` dizem isso em uma frase cada.
- R7 O relatório deve ter, por fluxo, estes campos: `id`, `nome`, `origem` (critério do aceite ou PRD), `resultado` (`passed`, `failed`, `not-run`), `passos` (o que fez e o que viu), `motivo` (obrigatório em `failed` e `not-run`), `prints` (caminhos relativos). `passed` significa observado.
- R8 O `tester` deve gerar a lista de fluxos do aceite ou do PRD e devolvê-la no relatório. Fluxo que ele inventa sem origem no aceite não deve entrar; ideia nova vai como decisão em aberto.
- R9 O escopo do navegador é só o Chromium do WSL pela janela do WSLg (`--browser chromium`). Ficam fora: Chrome do Windows, CDP, plano B, execução noturna e computer use.
- R10 A `ui-verification` deve mudar assim: o `tester` pode usar o navegador que o Playwright MCP já abre. Ela continua proibindo instalar navegador, driver ou pacote. Ela continua mandando `not-run` quando não há navegador. O caminho das capturas (`tasks/<id>/evidence/`) fica como está.
- R11 O `qa-verifier` e o `tester` não devem se sobrepor. O `qa-verifier` roda build, testes e o aceite sem navegador e deixa as linhas de interação `not-run`, citando o `tester`. O `tester` só exercita fluxos no navegador. O Coordenador junta as duas matrizes.
- R12 O `doctor` deve detectar o Playwright MCP por observação do Coordenador (busca de ferramenta `browser_navigate`), sem instalar e sem rodar `npx`, e imprimir o comando de registro com a versão fixada `@playwright/mcp@0.0.88` (nunca uma versão flutuante), o `--user-data-dir` numa pasta nova dedicada ao `tester`, fora do repositório e nunca o perfil do navegador do dia a dia (o dono escolhe o caminho ao registrar; `--isolated` serve quando não precisa guardar login) e o `--output-dir` em `<harness dir>/tasks` (emenda 1.25.0). Sem lista de ferramentas MCP no host, imprime `não observável`.
- R13 Um agente novo deve ser minor: a entrega sai em 1.24.0 (ADR-017), com `docs/contrato.md` e `internal/kit/contrato_test.go` no mesmo PR, e `dh validate` limpo.
- R14 O texto do PRD, dos docs e do agente deve ficar em pt-BR (ADR-011); commits, código e comentários, em inglês.
- R15 A prova de clone limpo deve valer: o PR toca `internal/` (`AGENTS.md`).

## 4. Docs

- `.agents/tester.md`: agente novo (fonte canônica); na 1.25.0, `tools:` explícito, limites das travas e prints com `filename` absoluto.
- `adapters/claude-code/plugin/hooks/lib/tester-guard.ts` (mais `panel.ts` e os testes dos mods) e `docs/adr/ADR-005-trava-de-runtime-por-mod.md`: as três travas do `tester` (emenda 1.25.0).
- `.skills/ui-verification/SKILL.md`: as duas proibições de instalar (linhas 38 e 45) e o papel dono.
- `.commands/verify.md`: ramo "tela" e despacho do `tester`.
- `.commands/doctor.md` (comando de registro com versão fixada, perfil dedicado e `--output-dir <harness dir>/tasks`) e `.skills/project-onboarding/SKILL.md` (só remete ao `/dh:doctor`): linha `playwright-mcp` e comando.
- `.agents/coordinator.md`: quando despachar o `tester`.
- `.agents/qa-verifier.md`: fronteira com o `tester` (R11).
- `internal/kit/validate.go`, `internal/kit/validate_test.go`, `internal/build/antigravity_test.go`: contagem 14.
- `docs/contrato.md` e `internal/kit/contrato_test.go`: o agente novo na superfície.
- `docs/glossario.md`: termo `tester`.
- `CHANGELOG.md`, `README.md`, `docs/tutorial.html`: entrada, contagem e uso.
- `dist/`: gerado por `go run ./cmd/dh build`.
- `AGENTS.md`: inalterado. Conferido com grep em 2026-12-19: ele não cita a contagem de agentes; a verificação por nível (ADR-020) trata do `qa-verifier`, e o `tester` é só sob pedido, fora dos níveis.
- `docs/adr/`: nenhum ADR novo nem alterado; o ADR-017 já cobre agente novo como minor.

## Apêndice

### Fora de escopo

Chrome do Windows e CDP (porta 9222), plano B, execução noturna, computer use, instalação do MCP pelo kit, `dh abrir` (PRD-041).

### Riscos e decisões pendentes

- Decidido (dono, 2026-12-19, "decisão do dono") Q1: o dono escolhe o `--user-data-dir` ao registrar o MCP e o `doctor` sugere uma pasta fora do repositório; sem login persistente no kit (R12).
- Decidido (dono, 2026-12-19, "decisão do dono") Q2: o `--output-dir` do MCP aponta direto para `tasks/<id>/evidence/` do harness dir; o `tester` não recebe `Bash` para copiar (R1, R2).
- Decidido (dono, 2026-12-19, fonte item 4): o `tester` roda sob pedido ou quando a tarefa marca tela, nunca por padrão; marcada a tela, roda depois do `qa-verifier` no `/dh:verify`. Não bloqueia R6 nem o aceite 5.
- Risco: `Write` não se restringe por caminho no `tools:`; R2 é regra de instrução, sem trava.

## Resumo executado

Escrito em 2026-12-19 sobre o commit `4220943` da branch `feat/prd-042-a` (base `3b7c002`), antes do push e do merge. Fontes: `git diff 3b7c002 HEAD --stat`, os tickets `PRD-042-A` e `PRD-042-TA` e os relatórios em `tasks/PRD-042-A/reports/` e `tasks/PRD-042-TA/reports/` do harness dir. Este resumo não reexecutou nenhuma checagem; os resultados vêm dos relatórios.

**Entregue.** O kit ganhou o 14º agente, `tester` (`.agents/tester.md`), que gera a lista de fluxos do aceite ou do PRD, os exercita pelo Playwright MCP e devolve `passed`, `failed` ou `not-run` por fluxo com prints e `tester-report.md` em `tasks/<id>/evidence/`; o `/dh:verify` ganhou o ramo "tela", o `/dh:doctor` imprime `playwright-mcp: presente|ausente|não observável` e o kit continua sem instalar nem declarar MCP (1.24.0). Tudo isso está provado só como texto e contagem; nenhum fluxo real com navegador foi exercitado.

**Regras.**

- R1 Honrada. `tools:` de `.agents/tester.md` traz `Skill`, `Read`, `Grep`, `Glob`, `ToolSearch`, `Write` e `mcp__playwright`, sem `Bash`, `Edit`, `Agent` nem `NotebookEdit`; `TestTesterToolsAreRestricted` e a mutação b do QA (`Bash` na lista) falha como esperado (`qa-1.md`). `MinAgents` é 14 (`internal/kit/validate.go`, `validate_test.go`, `antigravity_test.go`; mutação a falha).
- R2 Honrada como instrução, sem trava. `.agents/tester.md` (Limites) manda escrever só em `tasks/<id>/evidence/` e diz que a ferramenta `Write` não restringe caminho; nada impede a escrita em outro lugar. Só o texto está provado (`TestTesterBoundariesAndNotRun`). O risco do apêndice continua valendo.
- R3 Honrada, só no texto. `.agents/tester.md` (Limites) proíbe código, teste, fixture e os quatro registros e manda devolver memória e incidente ao Coordenador; `TestTesterBoundariesAndNotRun`.
- R4 Honrada. Nenhum arquivo do kit manda criar `.mcp.json` nem rodar `npx` (a única menção, `tester.md`, é proibitiva); `TestKitNeverCreatesMCPConfig` e a mutação f do QA falham como esperado. O limite do teste é que uma instrução positiva na mesma linha de um "não" passaria (`qa-1.md`, Achados).
- R5 Honrada, só no texto. `.agents/tester.md` manda `not-run` com o motivo `sem Playwright MCP` e proíbe instalar navegador, driver e pacote; mutação c1 falha como esperado.
- R6 Honrada. `.commands/verify.md` (ramo "tela") e `.agents/coordinator.md` dizem "nunca por padrão", só a pedido do dono ou com `Tela: sim` no PRD da tarefa, depois do `qa-verifier`; `TestVerifyAndCoordinatorSayNeverByDefault` e a mutação d. A revisão r1 achou que `TASK.md` não tem campo de tela; o gatilho passou a ser a linha `Tela:` do PRD (`templates/PRD.md`).
- R7 Honrada, só no texto. Os sete campos por fluxo estão em `.agents/tester.md` (Procedimento, passo 7), fixados por `TestTesterReportHasTheSevenFields`.
- R8 Honrada, só no texto. `.agents/tester.md` (passo 1): "Fluxo sem origem no aceite não entra"; ideia nova vai como decisão em aberto.
- R9 Honrada, só no texto. `.agents/tester.md` (Limites) restringe ao Chromium do WSL pela janela do WSLg e exclui Chrome do Windows, CDP, execução noturna e computer use; o comando impresso pelo doctor leva `--browser chromium`.
- R10 Honrada. `.skills/ui-verification/SKILL.md` deixa o `tester` usar o navegador do MCP e mantém a proibição de instalar nos dois pontos (tabela e passo 2); `TestUIVerificationForbidsInstallAndCitesTester` e a mutação e.
- R11 Honrada, refinada pelo Coordenador na revisão. A fronteira só vale quando o `tester` é despachado: `.agents/qa-verifier.md` (Limites) deixa a interação `not-run`, citando o `tester`, só quando o despacho diz que ele foi despachado (ramo "tela" do `/dh:verify`); sem `tester` despachado, inclusive no `/dh:review feature`, o `qa-verifier` segue com Playwright headless. O refinamento resolveu o conflito que a revisão de dúvida apontou com `.commands/review.md`, que não foi editado. `TestQAVerifierLeavesInteractionToTester`.
- R12 Honrada, só no texto. `.commands/doctor.md` e `.skills/project-onboarding/SKILL.md` mandam observar `browser_navigate` por busca de ferramenta, sem `npx` e sem escrever arquivo, e imprimir os três estados e o comando do spike; `TestDoctorDetectsPlaywrightMCPReadOnly`. Limitação conhecida: o `--output-dir` do comando leva `<id>` literal; trocar de tarefa exige novo registro, e o `tester` registra como limitação o print que não cair em `evidence/` (achado Minor da revisão de dúvida, não tratado por decisão do dono Q2).
- R13 Honrada. Versão 1.24.0 em `internal/build/build.go`, `.claude-plugin/marketplace.json`, `harness-manifest.json` e `dist/`; `docs/contrato.md` cita o `tester` como minor (ADR-017). O `internal/kit/contrato_test.go` não foi alterado: ele só confere comandos e `usage()`, e agente não faz parte da superfície que ele lê. `dh validate .` com 14 agentes e 0 erros (`qa-1.md`).
- R14 Honrada. Texto do agente e dos docs em pt-BR; commits e comentários de teste em inglês (`git log` de `3b7c002..HEAD`).
- R15 Honrada. Clone limpo no QA do PRD-042-TA: `git clone . <tmp>`, `go run ./cmd/dh build` e `dh validate .` lá com 0 erros, e sha256 dos 7 arquivos de `dist/claude-code/dev-harness/bin/` iguais aos da árvore (`qa-1.md`).

**Tickets.**

- PRD-042-A, lane backend, `Doubt: yes`. Revisão de dúvida r1 (`doubt-opencode-1.md`): `request changes`, 3 Major e 2 Minor, tratados no código (R11 refinada, URL de entrada passada pelo Coordenador, gatilho no PRD); `code-opencode-1.md`: `approve` com 4 Minor, resolvidos no commit `4220943`; `code-opencode-2.md` (r2): `approve`, 0 achados. Evidência: `go test ./...` passou na r2; `dh validate .` não foi rodado pelo revisor (limite do despacho).
- PRD-042-TA, lane teste (unitário). `qa-1.md`: matriz `passed` nos critérios 1 a 10, critério 11 `not-run`; 8 mutações (a a h) falharam como esperado e foram revertidas; clone limpo com sha256 igual; caminho crítico tocado: não; sem defeito de produção. Arquivo: `internal/kit/tester_prose_test.go` (9 testes).

**Docs.** Atualizados no PR: `README.md` (parágrafo do `tester`), `docs/tutorial.html` ("14 agentes" e o ramo "tela" do `/dh:verify`, com o doctor), `docs/contrato.md` (agente novo como minor), `docs/glossario.md` (verbete `tester`), `docs/plano-produto.html` (contagem), `docs/roadmap.html` (chip 1.24.0, card Entregue, "releases 0.1.0 a 1.24.0", 14 papéis), `CHANGELOG.md` (1.24.0), `adapters/antigravity/README.md` (tabela de `tools`, o `tester` só com `read_file`) e `.claude-plugin/marketplace.json`. Conferência deste resumo: leitura do diff e dos arquivos, sem lacuna achada; a checagem do roadmap (`dh validate`) é do `qa-verifier`.

**Fora de escopo.** Chrome do Windows e CDP, plano B, execução noturna, computer use, instalação do MCP pelo kit e `dh abrir` (PRD-041), como no apêndice. Também ficam fora: o Aceite 11 (prova manual do `tester` numa tarefa real com UI, com pelo menos 3 fluxos), que está `not-run` e pendente, sem chave de gate; no Antigravity o `tester` perde `Write` e as ferramentas `mcp__*` e só tem `read_file`, então todo fluxo sai `not-run`; e a revisão `code` não rodou `dh validate`.

## Emenda 1.25.0 (SEC-042)

Uma revisão de segurança da 1.24.0 (2026-12-19) achou que uma página web com injeção de prompt podia induzir o `tester` a escrever fora de `tasks/<id>/evidence/` (R2 era só instrução) e a levar dado para fora pela navegação. A emenda fecha os achados com três travas no mod do Claude Code (escrita, navegação e skill) e texto do kit. Ela substitui o risco "R2 é regra de instrução, sem trava" do apêndice, só no Claude Code. Numeração R1 a R15, Status, Resumo executado e Aceites não mudam; o Aceite 11 continua pendente.

- S1 O mod nega `Write` e `Edit` do subagente `dh:tester` fora de `<harness dir>/tasks/<id>/evidence/`, pelo caminho real (`..`, `~`, caminho relativo ao cwd e link resolvidos pelo ancestral existente mais próximo; comparação por segmentos de caminho). Arquivo novo e subpasta nova dentro de `evidence/` passam. A trava cobre também o `filename` (ou `path`) das ferramentas `mcp__playwright__*` do `tester`, que o servidor MCP grava sozinho: só caminho absoluto LITERAL dentro de `evidence/` (começa com `/` ou com letra de drive e `:\` ou `:/`); relativo e `~` no início são negados, porque o servidor não expande `~` nem sabe o cwd do hook. No POSIX a barra invertida é caractere comum, não separador (`evidence\a.md` não está dentro de `evidence/`). O tipo do agente é comparado sem diferenciar caixa. Os denies valem em `tool.call` mesmo sem `tool.check`; o `tool.check` os repete. Outros agentes, o curador e a sessão principal não mudam.
- S2 Em qualquer ferramenta `mcp__playwright__*` do `tester` com `url` (`browser_navigate`, `browser_tabs` com `action: new`), `http`/`https` de `localhost`, `127.0.0.0/8` e `[::1]` segue o motor; outro host pergunta ao dono (`ask`, com o `href` normalizado pelo parser, cortado em 200 caracteres e com `(+N caracteres)` do que sobrou, e o host na mensagem; crase e caractere de controle saem escapados; `localhost.evil.com`, `127.0.0.1.evil.com`, `localhost@evil.com` e `0.0.0.0` perguntam); `file:`, `data:`, `javascript:`, `ftp:`, `blob:`, `chrome:`, `about:` e URL que não dá para analisar são negados em `tool.call`, de modo que a trava não some se o `tool.check` não disparar; o `tool.check` repete esses denies sobre o `input` aninhado (onde uma chave `tool` ou `agentId` da entrada não sobrescreve o campo do motor), repete também a trava de `Write` e `Edit` nativos do S1 (negando o `file_path` fora de `evidence/`) e é o único que pergunta. Valor que não é texto vira mensagem constante, e um erro ao julgar a chamada do `tester`, em `tool.call` ou em `tool.check`, nega (falha fechada).
- S3 `tools:` do `tester` é a lista explícita de R1, sem `Grep`, `Glob`, `browser_evaluate`, `browser_run_code_unsafe` nem `browser_file_upload`.
- S4 O comando do `/dh:doctor` fixa `@playwright/mcp@0.0.88` (medida em 2026-12-19), usa perfil dedicado ao `tester` (ou `--isolated`) e `--output-dir <harness dir>/tasks`; o print vai com `filename` absoluto `<harness dir>/tasks/<id>/evidence/<nome>.png`, e sem `filename` ele cai fora de `evidence/` e vira limitação.
- S5 `tester.md`, `/dh:doctor`, `project-onboarding` e `ui-verification` dizem a mesma coisa sobre prints e perfil.
- S6 O comando de registro não tem `--port` (o servidor MCP fala por stdio, sem ouvinte HTTP): Host e Origin não se aplicam.
- S7 O mod só deixa o `tester` chamar a skill `ui-verification`: qualquer outro nome de `Skill` é negado com mensagem constante, em `tool.call` e em `tool.check`, e só para o `tester` (sem ela, uma skill com `context: fork` abriria subagente de outro tipo fora das travas); o nome do campo do `Skill` no motor não está provado, por isso a trava lê `skill` e `name`.

**Limite aceito (decisão do dono, 2026-12-19).** Redirecionamento, clique e formulário dentro da página não passam pelo hook, só a chamada da ferramenta. A pergunta na navegação NÃO protege a saída de dados por digitação (`browser_type`, `browser_fill_form`), o envio de formulário nem o redirecionamento. O `Read` do `tester` não tem trava de caminho: uma página que o induza pode fazê-lo ler segredo local. O dono aceitou esse risco e não pediu trava de `Read`. O `tester` também escreve em `evidence/` de qualquer tarefa (pode forjar o relatório de outra). Se o mod recarrega, o mapa de agentId para tipo se perde e a trava fica inativa até o próximo despacho do `tester`, e um `tester` que já está rodando continua sem trava até terminar (falha aberta para tipo desconhecido, ADR-005).

**Portabilidade.** As três travas (escrita, navegação e skill) valem só no Claude Code. No OpenCode e no Antigravity (onde o `tester` nem tem `Write` nem `mcp__*`) as regras valem só em prosa.
