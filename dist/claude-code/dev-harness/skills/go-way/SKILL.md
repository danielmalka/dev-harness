---
name: go-way
description: Use quando o projeto for Go e a fatia escrever ou mexer em código Go (builder, lane backend) ou revisar código Go (reviewer, modo code): layout por domínio, nomes, tipos, interfaces, erros, testes, telemetria e entrega. Não use em projeto que não é Go, para impor o layout a um módulo Go existente (lá ele é só sugestão) nem para introduzir telemetria num projeto que não a tem.
author: malka
metadata:
  provenance: adapted
  sources: ["go-way (skill do dono)", "go-screaming-architecture (skill do dono)", "decisões do dono de 2026-12-03, cartão 353"]
---

# Go do jeito do dono

## Visão geral
Regras para código Go novo e para o código Go que a fatia mexer: a árvore grita o domínio, o domínio é puro, as dependências apontam para dentro e o erro sobe até o `main`. O detalhe longo fica em `references/`, lido só quando preciso: `references/layout.md` (árvore de pastas e papel de cada arquivo) e `references/exemplos.md` (domínio `book` de referência).

## Quando usar
- Builder, lane `backend`, em projeto Go (`go.mod` no repositório ou perfil `go-api`): para o código Go novo ou mexido na fatia.
- Reviewer, modo `code`, em projeto Go: para conferir o código Go novo ou mexido.

## Quando não usar
- Projeto que não é Go.
- Para reescrever um módulo Go existente no layout desta skill: ver Alcance.
- Para escolher ou introduzir telemetria: ver a seção 7.

## Alcance
- Vale daqui para frente: código novo e código mexido. O código que a fatia não toca fica como está.
- Em projeto Go existente, o agente pode SUGERIR adequar o projeto ao layout (`references/layout.md`), como linha de relatório. Não é regra, não bloqueia a entrega e não vira achado bloqueante de revisão.
- As instruções do projeto prevalecem; um conflito com elas vai ao Coordenador.

## Regras

### 1. Pacotes e layout
1. A árvore grita o domínio: `internal/book`, não `models`, `utils` ou o nome da tecnologia. Pacote fornece algo, não guarda arquivos genéricos.
2. Proibido pacote `util`, `helper`, `common` ou `shared`. Código compartilhado ganha um nome com responsabilidade única (`crypto`, `validator`, `jsonparser`).
3. Domínio e adapters ficam em `internal/`: o domínio (`internal/book/`), os driven adapters dele (`internal/book/postgres/`) e os driver adapters (`internal/http/`, `internal/event/`). Vale para aplicação, serviço e CLI que não publica biblioteca.
4. Entrypoints em `cmd/` (`cmd/api` só com o `main.go`; `cmd/appctl` para CLI, worker ou script) e configuração em `config/`. Árvore completa em `references/layout.md`.

### 2. Domínio e camadas
1. `book.go` tem só as entidades puras e as interfaces `UseCase` e `Repository`; sem import de framework, driver de banco ou transporte, e sem tags JSON.
2. `service.go` implementa `UseCase`, só com regra de negócio e validação, e fala com o mundo só pelo `Repository` injetado.
3. O adapter de banco implementa `Repository` e isola SQL, ORM, mapeamento e transação.
4. A camada de transporte (HTTP, gRPC, Kafka) traduz a entrada para chamadas de `UseCase` e faz a transformação de dados. Nenhum objeto de framework (`gin.Context`, `echo.Context`) entra no domínio.
5. Imports numa direção só (`main` > `http` > `service` > `repository`), sem ciclo. Domínios vizinhos não dependem um do outro: a orquestração fica na camada de entrada.

### 3. Tipos, valores e interfaces
1. Tipos próprios para conceitos do domínio (`type category int`).
2. Semântica de valor para dado e entidade (`Book`), inclusive nas assinaturas de `UseCase` e `Repository`; ponteiro para comportamento, serviço, API e adapter (`*service`).
3. Interfaces pequenas, compostas quando preciso (`Reader`, `Writer`). O código depende de interface, não da implementação.

### 4. Nomes
1. Pacote de adapter leva o nome do papel, não da biblioteca: `internal/http/server`, não `internal/http/fiber`. A lib é importada com o nome natural.
2. Apelido de import só quando inevitável (o pacote de instrumentação se chama como a lib: `fibertrace`, `kafkatrace`, `sqltrace`); antes, tente renomear o pacote local. Apelido é cheiro de nome errado.
3. Tipo e arquivo se chamam pelo que são: `ErrorMessage`, não `DefaultResponse`; `response.go` com só erros pede outro nome.
4. Sem gagueira: `book.Service`, não `book.BookService`; `log.Info()`, não `log.LogInfo()`.
5. Sem `Get` em acessor simples: `customer.Name`, não `customer.GetName()`.
6. Nome pela distância: uma letra em laço e escopo mínimo (`i`, `x`); letra repetida para fatia curta (`var bb []Book`); nome descritivo em escopo longo.

### 5. Contexto e erros
1. Toda função de negócio recebe `context.Context` como primeiro parâmetro; o último retorno é `error`.
2. Camada intermediária não trata, não engole e não loga o erro. Embrulhar com contexto é permitido (`fmt.Errorf("salvar livro: %w", err)`). O erro sobe até o `main`, a porta de entrada e saída da aplicação.

### 6. Testes
1. Cada comportamento é testado uma vez, na camada dona. Não teste o parsing de uma lib que já tem teste próprio.
2. Teste de integração organizado por fluxo de negócio (`integration_suite/`), não por tecnologia, com build tag `integration`, uma variável de ambiente e alvo próprio (`make test/integration`).
3. Ida e volta com broker ou banco real dentro do pacote do adapter é teste de serviço: `service_broker_test.go` com a tag `integration`, não `integration_test.go`.
4. Rode `go test -race ./...` e `go vet -tags integration ./...`.

### 7. Telemetria (condicional)
Antes de aplicar esta seção, confirme que o projeto tem telemetria (SDK de APM ou tracer ligado no `main`). Sem evidência no repositório, pergunte ao Coordenador, que pergunta ao dono; sem telemetria confirmada, não aplique nada daqui e não introduza telemetria.
1. Antes de escolher lib, veja o que os outros serviços da organização usam; prefira o SDK oficial do APM adotado (com os contribs de HTTP, mensageria e `database/sql`) a propagação de contexto escrita à mão.
2. O tracer liga no `main` por flag de ambiente (`TRACING_ENABLED`); agente, amostragem, serviço e env vêm das variáveis padrão do SDK, sem chave própria.
3. Span nunca leva texto de erro nem valor de parâmetro: o driver SQL não registra o erro no span; no consumo de mensagens, só marque o span como erro. Se o middleware HTTP registra o erro que o handler retorna, o handler traduz o erro no corpo da resposta e não devolve o erro cru.
4. Span só para o que tem pai: ignore conexão, ping, prepare, close, begin, commit e rollback. `/health` e requisição recusada por autenticação não geram span.
5. Teste de tracing usa o tracer de teste do SDK (`mocktracer`) e confere pai e filho, ausência de dado pessoal e comportamento sem header de contexto; sem helper próprio.

### 8. Entrega
1. Cada commit compila e passa no `go vet`. Histórico segue a regra do kit: amend só antes do push, nunca `--force`.
2. Evidência no PR é a funcionalidade rodando (curl, linhas no banco, mensagens e headers na fila, trace), não a saída de testes. O que vai no corpo do PR: item 16 da `delivery-readiness`.
3. Dockerfile: cache mounts do BuildKit, `-trimpath -ldflags='-s -w'`, imagem final mínima (`scratch` quando der) e usuário não root.

## Na revisão
O reviewer cita a regra pelo número (ex.: `go-way 5.2`) e o local. Desvio no código novo ou mexido é achado normal, com a severidade que o dano justifica. Layout de código antigo que a fatia não tocou é, no máximo, sugestão.

## Relacionado
`incremental-implementation` (disciplina da fatia), `code-review` (método da revisão), `api-contracts` (contrato público antes da implementação), `data-migrations` (esquema e migração).
