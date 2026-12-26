# PRD-043 · Preparo para o time

| Campo | Valor |
|---|---|
| Status | implementado na 2.2.0, em PR; aguarda a revisão do dono |
| Responsável | Malka |
| Criado / atualizado | 2026-12-23 / 2026-12-23 |
| Tickets | AUTO-4-1 a AUTO-4-5 |

## 1. Problema

O time do dono começa a usar o kit em janeiro, em macOS e Linux. O Windows é opcional. Palavras do dono: "Quero adicionar versão para o dh em windows, linux e macos."

Fatos lidos no código em 2026-12-23:

- O `runGate` roda o comando de gate com `cmd /C` no Windows (`cmd/dh/triagem_diff.go`). O `cmd` não separa comandos por `;`.
- O CI roda só em Linux (`.github/workflows/ci.yml`).
- O plugin não põe o `dh` no `PATH` (`README.md`).
- O mod do Claude Code nega commit e PR com menção a IA para todos os usuários (`adapters/claude-code/plugin/hooks/lib/gate.ts`).

Relatos de uma análise anterior, não reproduzidos aqui:

- No Windows, um gate unido por `;` não rodou em sequência, e a triagem devolveu 0.
- 9 testes de `cmd/dh` falham no Windows: 3 por CLI falsa sem `.exe`, 2 de gravação concorrente (só quando iniciados pelo WSL), 1 por aspas no caminho e 2 por barra invertida entre aspas duplas no YAML.
- O dono publicou a release v2.1.0 à mão, com 5 binários e `SHA256SUMS`.

## 2. Solução

- A checagem de gate no Windows nunca devolve 0 para um comando que o `dh` não executou por inteiro.
- O CI e a release testam o kit em Linux, macOS e Windows.
- Uma tag `v<versão>` publica a release com os binários, sem passo manual.
- O `README.md` diz como instalar o `dh` em cada sistema.
- A trava contra menção a IA fica desligada por padrão. O dono a liga na configuração dele.

- Tela: não, a mudança é de CLI, CI e documentação.
- Mock: não se aplica: sem tela.
- Referências: não se aplica: correção e automação de entrega, sem capacidade nova de produto.

## 3. Regras

- R1 No Windows, o `dh` deve recusar comando de gate com `;` fora de aspas. A recusa deve ter saída diferente de 0 e uma mensagem que cita o `;` e sugere `&&`. O `dh` não deve executar parte do comando. Em Linux e macOS, o `;` segue como hoje.
  - `Verifiable:` no Windows, o gate `exit 0; exit 1` dá saída de gate diferente de 0, e o gate `echo "a;b"` roda.
- R2 `go test ./...` deve passar em Linux, macOS e Windows. Um teste só pode ser pulado em um sistema com o motivo escrito no próprio teste. Um defeito do produto não deve ser escondido por teste pulado.
- R3 O CI deve rodar `go test ./...` nos três sistemas em todo PR, para achar a falha antes do merge e não só na tag.
- R4 Ao receber uma tag `v*`, o workflow de release deve rodar os testes nos três sistemas antes de publicar. Se um sistema falhar, o workflow não deve publicar nada.
- R5 A release deve conter os 5 binários do ADR-001 (linux amd64 e arm64, darwin amd64 e arm64, windows amd64) e o `SHA256SUMS`. Os binários devem ser os commitados no commit da tag.
- R6 O `README.md` deve dar, para Linux, macOS e Windows, até 5 linhas de instalação do `dh` no `PATH`. O `docs/tutorial.html` deve ficar em dia.
- R7 O mod deve perguntar ao dono (`ask`; até a 2.4.4, negar) sobre menção a IA em commit e PR somente quando o usuário ligar a opção na configuração global (`dh config set`). Sem a opção, o mod não deve perguntar nem negar.
- R8 As demais checagens de commit (gate pendente e drift) não devem mudar com a opção de R7.
- R9 A entrega não deve criar trava nova no mod.
- R10 O PR deve atualizar o `docs/contrato.md` com a chave nova de R7.
- R11 A entrega deve parar no PR aberto, sem merge, tag nem release, até o dono revisar e autorizar.

Fora de escopo: CLIs do npm (`.cmd`) no Windows, assinatura de binários e gerenciadores de pacote (Homebrew, winget, apt).

## 4. Docs

- README.md: instalação do `dh` por sistema (R6) e a opção de R7.
- docs/tutorial.html: os mesmos passos de instalação e a opção de R7.
- docs/contrato.md: a chave nova de R7 e a recusa do `;` no Windows (R1).

`AGENTS.md` não muda: a entrega não altera regra do kit. `docs/adr/` não muda: os 5 binários do ADR-001 continuam os mesmos.

## Apêndice

### Aceite

- Quando o gate tem `;` no Windows, então a triagem acusa falha e explica a correção (R1). [requirement]
- Quando um PR abre, então o CI mostra o resultado dos três sistemas (R2, R3). [requirement]
- Quando uma tag `v*` chega e os testes passam, então a release tem os 6 arquivos de R5 (R4). [requirement]
- Quando um colega segue a instrução do sistema dele, então `dh doctor` roda no terminal (R6). [requirement]
- Quando um colega sem a opção commita com menção a IA, então o mod não pergunta nem nega (R7). [requirement]
- Quando o dono liga a opção, então o mod pergunta ao dono (R7; emenda de 2026-12-26). [requirement]
- Quando a entrega termina, então existe um PR aberto e não há merge, tag nem release (R11). [requirement]

### Tickets sugeridos

1. Gate no Windows: recusa do `;` (R1).
2. Testes nos três sistemas e CI em matriz (R2, R3).
3. Workflow de release (R4, R5). Depende do ticket 2.
4. Menção a IA opcional (R7 a R10).
5. Instrução de instalação (R6). Entra no PR da entrega.

### Riscos e decisões pendentes

Cada ponto pendente tem uma premissa adotada. O PRD segue com ela até o dono decidir o contrário. Quem responde é o dono.

- Decisão pendente: "versão para Windows, Linux e macOS" pede também o comando `dh version`? Premissa: não; a frase pede binário testado, publicado e instalável por sistema. Recomendação: pedir `dh version` à parte se o suporte ao time precisar dele. Bloqueia: ticket 3, se a resposta for sim.
- Decisão pendente: no Windows, o `dh` executa o `;` ou recusa? Premissa: recusa (R1). Recomendação: recusar, porque dividir o comando exige interpretar aspas do `cmd`. Bloqueia: ticket 1.
- Decisão pendente: uma falha só no Windows, que é opcional, bloqueia a release? Premissa: bloqueia (R4). Recomendação: bloquear, porque a release publica o binário de Windows. Bloqueia: ticket 3.
- Decisão pendente: nome e padrão da chave de R7. Premissa: `ai_mention_guard`, `on` ou `off`, ausente vale `off`. Recomendação: a mesma. O dono roda `dh config set ai_mention_guard on` depois de atualizar. Bloqueia: ticket 4.
- Risco: ninguém rodou a suíte em macOS, e ela pode falhar no primeiro CI. Mitigação: o ticket 2 vem cedo, antes de janeiro.
- Risco: o macOS pode barrar um binário baixado pelo navegador (quarentena); hipótese não testada. Mitigação: a instrução de R6 diz como liberar, se o ticket 5 confirmar o bloqueio.
- Risco: a release automática e a criação manual podem disputar a mesma tag. Mitigação: depois da entrega, ninguém cria a release à mão.

## Emenda (2026-12-26, 2.4.5)

A negação de commit e PR com menção a IA virou pergunta (`ask`), ainda opt-in. Decisão do dono, exceção ao congelamento.
