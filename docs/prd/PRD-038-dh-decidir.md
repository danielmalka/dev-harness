# PRD-038 · `dh decidir`: formulário local de decisões que devolve JSON ao agente

| Campo | Valor |
|---|---|
| Status | entregue em 2026-12-17 |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-16 / 2026-12-17 |
| Tickets | PRD-038-A, PRD-038-TA (fatia A); PRD-038-B, PRD-038-TB, PRD-038-BF, PRD-038-TBF (fatia B); PRD-038-C, PRD-038-TC, PRD-038-CK, PRD-038-TCK (fatia C); plano em `tasks/PRD-038/PLAN.md` |
| Origem | cartão 490 do Organizar (projeto "Dev - Dev Harness"); decisões do dono de 2026-12-16 (lote 2.0 do dh: uma minor por fatia, sem 2.0 salvo quebra real) |
| Depende de | ADR-017 (contrato 1.0; subcomando novo nasce experimental), ADR-011 (pt-BR) |
| Relacionados | cartões 484 (discover com mock), 491 (`dh abrir`), 492 (Tester): o schema desta entrega é o contrato que o discover e o Tester vão ler |

## 1. Problema

Hoje o agente leva uma decisão ao dono como perguntas numeradas no chat, e o dono responde digitando ou colando texto. A resposta volta sem estrutura: o agente interpreta prosa, e nada registra depois "por que decidi isso". O cartão 490 pede um formulário no navegador que devolva as respostas em JSON.

Fatos do repositório (lidos em 2026-12-16):

- O `dh` não tem servidor HTTP nem recurso embutido: `net/http` e `go:embed` não aparecem em `cmd/` nem em `internal/`.
- `docs/decisoes/` não existe.
- A skill `requirements-discovery` e o papel `product-discovery` fazem a rodada de perguntas em prosa, uma bloqueante por vez; o Coordenador pode agrupar perguntas independentes na recepção.
- No WSL do dono há um shim `~/.local/bin/xdg-open` que repassa só URL ao navegador do Windows.
- O contrato 1.0 já admite subcomando experimental (`dh triagem`, `docs/contrato.md` §2) e o `usage()` tem a lista `experimentais:` (`cmd/dh/main.go:428`).

Hipóteses (não verificadas):

- No WSL do dono, uma URL `http://127.0.0.1:<porta>` aberta pelo shim chega ao servidor do WSL (`networkingMode=mirrored`, segundo o cartão). Seria falsa se o navegador do Windows não alcançar a porta.
- A aba fechada pode ser detectada pelo servidor em até 10 s. Seria falsa se o navegador não enviar o aviso ao fechar; o planejador mede e escolhe o mecanismo.

## 2. Solução

O agente grava um `perguntas.json` e roda `dh decidir perguntas.json`. O `dh` sobe um servidor em `127.0.0.1`, abre a URL, mostra um formulário e imprime no stdout o `respostas.json` quando o dono clica em Enviar. O agente lê o stdout e segue, sem copiar e colar.

Uma capacidade, entregue em três fatias, uma minor cada:

- **A. Schema v1 e validação.** O campo `versao` identifica o schema. O subcomando nasce com uma ação só: `dh decidir --validar <perguntas.json> [<respostas.json>]` valida a entrada e, se vier, a saída contra as perguntas. O agente confere o que escreveu antes de incomodar o dono. Nasce experimental.
- **B. Servidor e formulário.** `dh decidir <perguntas.json>` sobe o servidor em `127.0.0.1` numa porta livre, serve a página embutida (HTML, CSS e JS dentro do binário, sem dependência nova), abre a URL e devolve as respostas no stdout. Códigos de saída: enviar = 0, fechar sem enviar diferente de 0. Depende da A.
- **C. Sem navegador, cópia em disco e integração.** `--sem-navegador` e `--respostas <arquivo|->` cobrem o dono sem navegador (SSH, VPS); `--gravar` guarda a cópia em `docs/decisoes/<AAAA-MM-DD>-<tema>.json`; a skill `requirements-discovery` e o `/dh:discover` passam a oferecer o formulário. Depende da A e da B.

### Schema v1 (contrato desta entrega)

`perguntas`: `{versao: 1, tema, contexto, itens: [{id, titulo, contexto, tipo, opcoes: [{id, rotulo, descricao}], recomendacao, obrigatoria}]}`.

- `tipo` vale `escolha` (uma opção), `multipla` (uma ou mais opções), `ok_ajustar_rejeitar` (sem opções) ou `texto` (resposta livre).
- `descricao` da opção é a consequência de escolhê-la. `recomendacao` é texto livre.

`respostas`: `{versao: 1, tema, respondido_em, itens: [{id, decisao, opcao_id?, opcao_ids?, texto?}]}`.

- `decisao` vale `ok`, `ajustar` ou `rejeitar` (tipo `ok_ajustar_rejeitar`), `escolhida` (tipos `escolha` e `multipla`), `texto` (tipo `texto`) ou `pulada` (item não obrigatório sem resposta).
- `opcao_id` vale para `escolha`; `opcao_ids` (campo novo, o cartão previa só `opcao_id`) vale para `multipla`.
- `respondido_em` segue RFC 3339 com fuso.

Termos: **dono** é quem responde ao formulário; **agente** é quem grava as perguntas e lê as respostas; **fronteira** é o conjunto de perguntas independentes cujos pré-requisitos já estão resolvidos (skill `requirements-discovery`, passo 3).

### Aceite por fatia (lista fechada)

**Fatia A**

1. Quando `perguntas.json` está válido, então `dh decidir --validar` imprime `ok` e sai com 0. [requirement]
2. Quando o arquivo viola o schema (versão desconhecida, `id` repetido, `tipo` inválido, opção ausente em `escolha`, campo desconhecido), então o comando lista cada violação com o caminho do campo e sai com 1. [requirement]
3. Quando um `respostas.json` acompanha o `perguntas.json` e uma resposta viola as perguntas (item inexistente, opção inexistente, item obrigatório sem resposta, `ajustar` sem texto), então o comando recusa e sai com 1. [requirement]

**Fatia B**

1. Quando o agente roda `dh decidir perguntas.json`, então o `dh` valida a entrada, sobe o servidor só em `127.0.0.1`, imprime a URL no stderr e tenta abrir o navegador. [requirement]
2. Quando o dono responde 3 itens e clica em Enviar, então o stdout traz só o `respostas.json` validado e o comando sai com 0. [requirement]
3. Quando o dono fecha a aba ou clica em Cancelar sem enviar, então o comando sai com 2 sem imprimir respostas. [requirement]
4. Quando o envio viola o schema, então o servidor o recusa com a lista de violações, a página as mostra e o comando continua esperando. [requirement]
5. Quando o dono só usa o teclado, então ele percorre o formulário e envia, com foco visível e rótulos ligados aos controles. [requirement]

**Fatia C**

1. Quando o comando roda com `--sem-navegador`, ou o `dh` não consegue abrir o navegador, então ele imprime a URL no stderr e segue servindo, sem falhar. [requirement]
2. Quando o comando roda com `--respostas <arquivo|->`, então o `dh` valida esse arquivo contra as perguntas e o imprime no stdout, sem servidor. [requirement]
3. Quando o comando roda com `--gravar`, então a cópia das respostas fica em `docs/decisoes/<AAAA-MM-DD>-<tema>.json` do repositório atual. [requirement]
4. Quando a rodada de perguntas do `/dh:discover` tem pelo menos 3 perguntas independentes, então o Coordenador oferece o formulário em uma linha e mantém a prosa como padrão. [requirement]

## 3. Regras

### Gerais

- R1 O PRD, os docs e os registros do kit ficam em pt-BR (ADR-011); commits, código e comentários ficam em inglês.
- R2 O `dh decidir` deve ser subcomando Go do binário `dh`, sem dependência nova no `go.mod`: servidor com `net/http` e página com `go:embed`, ambos da biblioteca padrão.
- R3 Cada fatia deve sair numa minor própria (próxima minor livre no merge) e fechar com `go test ./...`, `go run ./cmd/dh validate .` e `go run ./cmd/dh build` sem diferença em `dist/`. Como toca `cmd/` e `internal/`, cada PR leva a prova de clone limpo (`AGENTS.md`).
- R4 Cada fatia deve levar as suas docs no mesmo PR e remover os restos que torna obsoletos; nenhum PR só de docs.
- R5 O subcomando deve nascer experimental (ADR-017): na mesma mudança, a linha `dh decidir` entra em `docs/contrato.md` §2 com a marca `experimental`, o `usage()` o lista depois de `experimentais:`, `contrato_test.go` cobre a lista e o CHANGELOG diz que é experimental.
- R6 Quando o texto do `usage()` do `dh decidir` muda numa fatia, então o uso completo em `docs/contrato.md` muda no mesmo PR.

### Fatia A: schema e validação

- R7 Quando `versao` é diferente de 1 ou ausente, então o `dh` recusa o arquivo e diz qual versão sabe ler.
- R8 Quando um `id` de item ou de opção se repete dentro do seu nível, então o `dh` recusa o arquivo.
- R9 Quando um campo não pertence ao schema, então o `dh` recusa o arquivo (campo desconhecido é erro, para pegar erro de digitação). Decisão de implementação da fatia A: chave repetida no mesmo objeto também é recusada, com o caminho do objeto e a chave, em `perguntas` e em `respostas`.
- R10 Quando `tipo` é `escolha` ou `multipla`, então o item deve ter de 2 a 10 opções; quando é `ok_ajustar_rejeitar` ou `texto`, então não deve ter opções.
- R11 O `id` de item e de opção deve casar `[a-z0-9_-]{1,40}`. A entrada deve ter de 1 a 50 itens; `titulo` até 200 caracteres; `contexto`, `descricao` e `recomendacao` até 2000 caracteres cada. Os limites são premissa do PRD e o planejador pode ajustá-los com justificativa. Decisão de implementação da fatia A: o `rotulo` de uma opção tem até 200 caracteres e o `texto` de uma resposta tem até 10 000; cada arquivo de entrada tem até 1 MiB.
- R12 Quando `respostas` não responde um item com `obrigatoria: true`, então a validação recusa. Quando um item não obrigatório fica sem resposta, então a validação o aceita com `decisao: pulada`. Decisão de implementação da fatia A: `obrigatoria` é campo obrigatório de cada item no schema, sem valor padrão.
- R13 Quando a decisão é `ajustar`, então o `texto` deve vir preenchido (ajustar sem dizer o quê não dá ação ao agente). Quando é `rejeitar`, então o `texto` pode vir vazio.
- R14 Quando `opcao_id` ou `opcao_ids` citam uma opção que o item não tem, então a validação recusa. Um item `escolha` deve ter exatamente 1 opção; um item `multipla` deve ter de 1 a N opções.
- R15 O `tema` deve ter de 1 a 80 caracteres. O `dh` deriva o nome de arquivo do `tema` por slug (`[a-z0-9-]`, sem barra, sem ponto inicial); `tema` que vira slug vazio é recusado.

### Fatia B: servidor e formulário

- R16 O servidor deve escutar só em `127.0.0.1`, numa porta livre escolhida pelo sistema, e nunca em `0.0.0.0`.
- R17 O comando deve imprimir no stdout somente o `respostas.json` (JSON indentado, uma vez, no envio válido). URL, avisos e erros vão para o stderr.
- R18 Códigos de saída: 0 enviou; 1 uso, entrada inválida ou E/S; 2 o dono cancelou (Cancelar, aba fechada ou Ctrl-C) sem enviar; 3 o tempo de `--espera` acabou. Os códigos valem para o `dh decidir` e não mudam entre minors.
- R19 Quando o dono fecha a aba sem enviar, então o servidor deve detectar o fechamento e sair com 2 em até 10 s; um recarregamento da página não deve cancelar. O mecanismo (aviso ao fechar, batimento ou outro) fica para o planejador, com teste.
- R20 O servidor deve aceitar um único envio válido, responder a página de confirmação e encerrar. Um segundo envio deve receber 409.
- R21 O texto de `perguntas.json` deve entrar na página como texto, nunca como HTML ou atributo sem escape: o texto vem do agente e pode citar arquivo, plano ou PR de terceiros.
- R22 A página não deve fazer requisição para fora de `127.0.0.1` (sem CDN, fonte externa ou script remoto) e deve funcionar sem rede.
- R23 A página deve vir sem nenhuma opção pré-selecionada e sem resposta pré-preenchida. A `recomendacao` aparece junto do item como texto, e o silêncio não é resposta (contrato do `product-discovery`).
- R24 A página deve estar em pt-BR e permitir operar só pelo teclado: controles nativos (`radio`, `checkbox`, `textarea`, `button`), cada controle com rótulo ligado, ordem de foco igual à ordem visual, foco visível, Enviar e Cancelar alcançáveis por Tab e a mensagem de erro anunciada (`aria-live`). Nenhum `tabindex` maior que 0.
- R25 Os testes da fatia B devem cobrir sem navegador real: o servidor com `httptest` (envio válido, envio inválido, segundo envio, cancelamento, escape de HTML) e uma checagem estática do HTML embutido (rótulos, `tabindex`, sem URL externa). A verificação por teclado em navegador real segue a skill `ui-verification` e fica registrada no PR.
- R26 O `dh` deve abrir a URL com o abridor da plataforma: `xdg-open` no Linux (inclui o shim do WSL), `open` no macOS e o abridor padrão no Windows. Quando a abertura falha, o `dh` não deve falhar: segue como em `--sem-navegador`.

### Fatia C: sem navegador, cópia e integração

- R27 Com `--sem-navegador`, o servidor continua em `127.0.0.1` e a URL sai no stderr, para túnel (`ssh -L`) ou para abrir à mão. O `dh` não deve ter flag que escute fora de `127.0.0.1`.
- R28 Com `--respostas <arquivo|->`, o `dh` não sobe servidor, valida o arquivo (ou o stdin, com `-`) como `respostas` das perguntas dadas e aplica R17 e R18 (0 válido, 1 inválido).
- R29 Com `--gravar`, o `dh` deve criar `docs/decisoes/` na raiz do repositório git da pasta atual, se faltar, e gravar `<AAAA-MM-DD>-<slug do tema>.json`. Quando o arquivo já existe, então grava `-2`, `-3` e assim por diante, sem sobrescrever. Fora de um repositório git, `--gravar` falha com código 1 antes de subir o servidor. O `dh` não grava essa cópia no harness dir. A cópia traz o conteúdo exato do stdout. Sem `--gravar`, o `dh` não deve criar `docs/decisoes/` nem arquivo algum (decidido pelo dono em 2026-12-16, P2).
- R30 A skill `requirements-discovery` e `.commands/discover.md` devem dizer que o Coordenador, na sessão principal, pode montar o `perguntas.json` a partir das decisões em aberto e rodá-lo; o `product-discovery` despachado devolve as decisões ao Coordenador e não roda o formulário.
- R31 O formulário deve levar só uma fronteira: perguntas independentes, com pré-requisitos resolvidos. Pergunta que depende de outra espera a rodada seguinte (mantém a regra "uma pergunta bloqueante por vez" do `product-discovery`).
- R32 A oferta do formulário deve ser uma linha, só com pelo menos 3 perguntas independentes na rodada; quando o dono recusa ou não responde à oferta, então a rodada segue em prosa numerada (a prosa continua padrão e nunca é removida). Decidido pelo dono em 2026-12-16 (P3).
- R33 O agente que roda o comando deve fazê-lo sem que o tempo limite do shell o interrompa antes da resposta (por exemplo, em segundo plano). A skill e o tutorial dizem isso em termos que valem para qualquer CLI, sem nome de ferramenta de um adaptador só.
- R34 Nenhuma fatia pode depender do mod do Claude Code, de hook nem de ferramenta que só exista num adaptador (portabilidade, `AGENTS.md`).
- R35 Quando o comando roda sem `--espera`, então ele espera sem limite de tempo; quando roda com `--espera <duração>` e o dono não envia nem cancela dentro dela, então o comando sai com 3 sem imprimir respostas (decidido pelo dono em 2026-12-16, P1).

## 4. Docs

- `README.md`: acrescentar `dh decidir` (experimental) à lista de subcomandos e uma linha de uso (fatias B e C).
- `docs/tutorial.html`: seção nova "Decidir num formulário", com o schema v1, um `perguntas.json` de exemplo, os códigos de saída, o modo sem navegador e o aviso de rodar sem tempo limite do shell (R33).
- `docs/contrato.md` §2: linha `dh decidir` como `experimental`, com o uso completo e o fato `cmd/dh/decidir*.go`; mais `internal/kit/contrato_test.go` e `cmd/dh/main.go` (`usage()`). Recomendação: manter experimental até a fatia C provar o desenho; promover a público numa minor posterior, por decisão do dono, depois de uso real (promover congela flags, códigos de saída e campos até a 2.0).
- `CHANGELOG.md`: uma entrada por fatia, dizendo que o subcomando é experimental.
- `docs/glossario.md` §7 (e `internal/kit/rotulos_test.go`): `perguntas.json`, `respostas.json` e os valores de `decisao`, porque agentes os leem; o planejador confere se a lista pede a inclusão. Conferido em 2026-12-16: sem inclusão (`rotuloPar` exige forma antiga em inglês e não há par); a cobertura fica no teste do pacote `internal/decidir`.
- `.skills/requirements-discovery/SKILL.md` e `.commands/discover.md` (fatia C): oferta do formulário, quem o roda e a fronteira (R30 a R32).
- `cmd/dh/main.go`, `cmd/dh/decidir*.go` e `internal/decidir/` (nome do pacote a critério do planejador): código e testes.
- `AGENTS.md`: sem mudança prevista. Se o dono fixar a decisão P2 ou P3 como regra, o planejador acrescenta a linha ao `AGENTS.md`.

## Apêndice

### Fora de escopo

- Serviço na VPS, hospedagem do formulário ou qualquer escuta fora de `127.0.0.1`.
- Integração com `grill-me`/`grilling` fora do kit (são skills pessoais do dono); o schema v1 é o contrato que elas podem ler, e o kit não as edita.
- `doc-template-html` linkar a decisão gravada (sugestão futura).
- Autenticação do formulário: o modelo de ameaça do kit é pessoal e local (decisão do dono, 2026-10-28).
- Histórico, edição ou reabertura de respostas já enviadas; várias rodadas na mesma janela.
- Tema visual elaborado, editor de `perguntas.json` na página e perguntas condicionais (um item que aparece conforme outra resposta).
- Telemetria, eval paga ou sonda nova (só a pedido do dono).
- Tester (cartão 492) e `dh abrir` (cartão 491): consumirão o schema depois; não fazem parte deste PRD.

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| Continuar só com prosa numerada no chat | É a dor do cartão: resposta sem estrutura e sem registro. A prosa continua como padrão e como recuo (R32). |
| Usar a ferramenta de múltipla escolha da CLI | Só existe em um adaptador (portabilidade) e o dono não a quer. |
| Formulário como arquivo HTML estático que o dono salva e devolve | Volta ao copia-e-cola; sem validação na saída. |
| Serviço na VPS | Fora do escopo do cartão e do modelo de ameaça local. |
| Subcomando público já na fatia A | O dono quer provar o desenho antes de congelar (ADR-017). |
| Schema com pergunta condicional | Cresce a página e o validador sem pedido do dono. |

### Riscos e decisões pendentes

- Risco: fechar a aba não avisar o servidor. · mitigação: R19 exige detecção em até 10 s, com Cancelar explícito e Ctrl-C como saídas garantidas; o planejador mede no navegador do dono.
- Risco: o shell do agente expira antes de o dono responder. · mitigação: R33 e a decisão P1.
- Risco: o dono não gosta de formulário (a preferência global dele é prosa). · mitigação: R32 mantém a prosa como padrão e a oferta curta.
- Risco: `contrato_test.go` aceita só as marcas já previstas. · mitigação: `dh triagem` já é experimental no teste; R5 repete o caminho dele.
- Nota de verificação: `go test ./...` não foi rodado na escrita deste PRD; o comportamento do shim `xdg-open` com a URL no WSL é não verificado (hipótese em §1).

**Decidido pelo dono em 2026-12-16** ("1 a 3) Segue nas suas recomendações."):

- P1, tempo limite: sem limite por padrão, `--espera <duração>` opcional, saída 3 (R18, R35).
- P2, `docs/decisoes/`: só com `--gravar` (R29).
- P3, oferta no `/dh:discover`: uma linha com pelo menos 3 perguntas independentes (R32).

Resolvidos pela exploração, sem pergunta: acessibilidade por teclado (R24, requisito, porque o custo é a escolha de controles nativos); sem navegador (R26, R27, R28, pelo formato que o cartão já descreve); estrutura de `multipla` e `ajustar` (R13, R14, premissa a validar).

## Resumo executado

- **Entregue**: o `dh decidir` experimental, em três fatias de uma minor cada (A `--validar` e schema v1, B servidor e formulário embutido, C `--sem-navegador`, `--respostas`, `--gravar` e a oferta no `/dh:discover`), como a Solução descreve. Nenhuma regra ficou sem honrar.
- **Regras**:
  - R1 a R4, R6: honradas. Texto do kit em pt-BR; sem dependência nova (só `net/http` e `go:embed`); cada fatia saiu com docs no próprio PR e com o `dist/` regenerado, e as versões dos PRs foram a próxima minor livre no merge (A 1.11.0, B 1.13.0, C 1.14.0, CK 1.16.0; `CHANGELOG.md`). Clone limpo com sha256 igual: `tasks/PRD-038-TB/reports/qa-2.md` (B), `tasks/PRD-038-TBF/reports/qa-2.md` (BF) e QA r2 do CK (relato do Coordenador).
  - R5: honrada. `dh decidir` entra como `experimental` em `docs/contrato.md` §2, no `usage()` e em `contrato_test.go`; cada entrada do `CHANGELOG.md` diz que é experimental. O uso completo mudou junto com o `usage()` em cada fatia (`tasks/PRD-038-TB/reports/qa-2.md`, critério 7).
  - R7 a R15: honradas (schema e validação, fatia A, PR #128; testes de tabela do TA). Os limites de `rotulo`, `texto` e arquivo ficam como decisões da A, registradas na seção 3.
  - R16 a R18, R20, R35: honradas. `TestDecidirServeEscutaSoEmLoopback`, stdout só com o JSON, saídas 0 a 3 e `--espera` (`tasks/PRD-038-TB/reports/qa-2.md`, critérios 1 a 4 e 6, com `go test -race` verde).
  - R19: honrada por teste, com relógio e carência injetáveis (`AbaFechadaCancelaERecarregarNao`, `qa-2.md` do TB; mecanismo `EventSource` com carência de 3 s). Limitação: a medição no navegador do dono (aba em segundo plano por mais de 5 min) não está registrada nos relatórios; só o Chromium do QA do BF exercitou a página.
  - R21 a R25: honradas. Texto como texto, sem URL externa, nada pré-marcado, rótulos ligados e sem `tabindex` maior que 0, provados por testes estáticos e por Chromium: `<img onerror>` sai literal, 0 requisição externa, 0 `:checked` ao carregar, 360 px sem rolagem horizontal (`tasks/PRD-038-TBF/reports/qa-2.md`). Firefox e WebKit: não rodados.
  - R26: honrada no código (`comandoAbrir` por `runtime.GOOS`; falha ao abrir não falha o comando, teste do TB). A hipótese 1 do §1 (o shim `xdg-open` do WSL alcança o servidor) segue não verificada nos relatórios.
  - R27 a R29: honradas (fatia C, PR #131): loopback fixo e sem flag de host; `--respostas` sem servidor; `--gravar` em `docs/decisoes/` com `O_EXCL` e sufixo. A revisão de segurança achou 1 LOW (link simbólico em `docs/` ou `docs/decisoes`), corrigido na própria fatia.
  - R30 a R34: honradas (CK, PR #133, 1.16.0). Texto portátil, sem ferramenta de adaptador, e nenhum arquivo em `adapters/**/hooks/` mudou (`code-opencode-2.md` do CK: critérios 1 a 5 cobertos por `internal/kit/decidir_prose_test.go`).
- **Tickets** (todos concluídos em 2026-12-17; veredito e evidência do Coordenador, `MEMORY.md`, e dos relatórios em `tasks/<id>/reports/`):
  - PRD-038-A (backend): entregue na PR #128, v1.11.0. Os relatórios de revisão CLI da A em `tasks/PRD-038-A/reports/` que li saíram `not-run` por falta de autenticação; o veredito final da A vem só do Coordenador.
  - PRD-038-TA (teste): testes de tabela por regra, mesma PR #128; evidência em `tasks/PRD-038-TA/reports/qa-refs.md`.
  - PRD-038-B (backend, doubt trust boundary): PR #130, v1.13.0. Code r2 approve; segurança, `claude` opus approve (a CLI `codex` ficou `not-run`, `rate_limited`). Uma rodada anterior pediu 3 mudanças, resolvidas na fatia (`tasks/PRD-038-B/reports/doubt-opencode-3.md`).
  - PRD-038-TB (teste): QA r2 APPROVED 7/7, sem achados, clone limpo igual (`tasks/PRD-038-TB/reports/qa-2.md`).
  - PRD-038-BF (frontend, doubt trust boundary): PR #130; code r2 approve; segurança R21 `claude` opus approve.
  - PRD-038-TBF (teste): QA r1 e r2 APPROVED, com mutações; 2 achados Minor da r1 corrigidos (`tasks/PRD-038-TBF/reports/qa-2.md`).
  - PRD-038-C (backend): PR #131, v1.14.0. Code r6 approve sem achados (`tasks/PRD-038-C/reports/code-opencode-6.md`); segurança `claude` opus approve, mais 1 LOW corrigido.
  - PRD-038-TC (teste): QA r1 a r6 APPROVED (corpo da PR #131; sem pasta de relatório).
  - PRD-038-CK (skill e comando, `harness-maintainer`): PR #133, v1.16.0. Code r1 e r2 approve sem achados (`tasks/PRD-038-CK/reports/code-opencode-2.md`).
  - PRD-038-TCK (teste de prosa): QA r2 APPROVED com clone limpo (sem pasta de relatório).
- **Docs**: `README.md`, `docs/tutorial.html` (seção "Decidir num formulário"), `docs/contrato.md` §2 e uso completo, `CHANGELOG.md` (1.11.0, 1.13.0, 1.14.0, 1.16.0), `docs/roadmap.html` por fatia, `.skills/requirements-discovery/SKILL.md` e `.commands/discover.md`. `docs/glossario.md` §7 sem inclusão, como já conferido no §4.
- **Fora de escopo**: tudo o que o Apêndice lista. Decisão do dono ainda aberta: promover `dh decidir` a público (hoje experimental, depois de uso real).
