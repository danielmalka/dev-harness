# PRD-042 · Papel `tester`: teste em tela com prints, sob pedido

| Campo | Valor |
|---|---|
| Status | aprovado |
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

- R1 O `tester` deve ser o 14º agente. Sua `tools:` fica restrita a `Skill`, `Read`, `Grep`, `Glob`, `ToolSearch`, `Write` e às ferramentas do Playwright MCP. Ele não deve ter `Bash`, `Edit`, `Agent` nem `NotebookEdit`.
- R2 O `tester` não deve escrever fora de `tasks/<id>/evidence/` (caminho de `dh harness-path --json`, campo `harness`). Prints e o relatório `tester-report.md` ficam lá. Os prints chegam lá porque o `--output-dir` do MCP aponta para essa pasta; o `tester` não copia nada.
- R3 O `tester` não deve escrever código, teste, fixture nem registro (`MEMORY.md`, `EPOCHAL.md`, `RISKS.md`, `FACTS.md`). Ele devolve ao Coordenador memória proposta e incidente.
- R4 O kit não deve instalar nem declarar MCP: nenhum `.mcp.json`, nenhuma chave de MCP em manifesto, nenhum `npx` rodado pelo kit (portabilidade para OpenCode e Antigravity).
- R5 Quando falta Playwright MCP, então o `tester` deve devolver `not-run` por fluxo e não deve instalar navegador, driver nem pacote.
- R6 O `tester` deve rodar sob pedido do dono ou quando a tarefa marca tela, e nunca por padrão. `/dh:verify` e o `coordinator.md` dizem isso em uma frase cada.
- R7 O relatório deve ter, por fluxo, estes campos: `id`, `nome`, `origem` (critério do aceite ou PRD), `resultado` (`passed`, `failed`, `not-run`), `passos` (o que fez e o que viu), `motivo` (obrigatório em `failed` e `not-run`), `prints` (caminhos relativos). `passed` significa observado.
- R8 O `tester` deve gerar a lista de fluxos do aceite ou do PRD e devolvê-la no relatório. Fluxo que ele inventa sem origem no aceite não deve entrar; ideia nova vai como decisão em aberto.
- R9 O escopo do navegador é só o Chromium do WSL pela janela do WSLg (`--browser chromium`). Ficam fora: Chrome do Windows, CDP, plano B, execução noturna e computer use.
- R10 A `ui-verification` deve mudar assim: o `tester` pode usar o navegador que o Playwright MCP já abre. Ela continua proibindo instalar navegador, driver ou pacote. Ela continua mandando `not-run` quando não há navegador. O caminho das capturas (`tasks/<id>/evidence/`) fica como está.
- R11 O `qa-verifier` e o `tester` não devem se sobrepor. O `qa-verifier` roda build, testes e o aceite sem navegador e deixa as linhas de interação `not-run`, citando o `tester`. O `tester` só exercita fluxos no navegador. O Coordenador junta as duas matrizes.
- R12 O `doctor` deve detectar o Playwright MCP por observação do Coordenador (busca de ferramenta `browser_navigate`), sem instalar e sem rodar `npx`, e imprimir o comando do spike, com o `--user-data-dir` sugerido numa pasta fora do repositório (o dono escolhe o caminho ao registrar) e o `--output-dir` apontando para `tasks/<id>/evidence/`. Sem lista de ferramentas MCP no host, imprime `não observável`.
- R13 Um agente novo deve ser minor: a entrega sai em 1.24.0 (ADR-017), com `docs/contrato.md` e `internal/kit/contrato_test.go` no mesmo PR, e `dh validate` limpo.
- R14 O texto do PRD, dos docs e do agente deve ficar em pt-BR (ADR-011); commits, código e comentários, em inglês.
- R15 A prova de clone limpo deve valer: o PR toca `internal/` (`AGENTS.md`).

## 4. Docs

- `.agents/tester.md`: agente novo (fonte canônica).
- `.skills/ui-verification/SKILL.md`: as duas proibições de instalar (linhas 38 e 45) e o papel dono.
- `.commands/verify.md`: ramo "tela" e despacho do `tester`.
- `.commands/doctor.md` e `.skills/project-onboarding/SKILL.md`: linha `playwright-mcp` e comando.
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
