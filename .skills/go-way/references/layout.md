# Layout de referência (domínio `book`)

Lido sob demanda pela skill `go-way` (seção 1). Vale para código novo; num módulo existente, é sugestão (seção Alcance).

```text
├── cmd/
│   ├── api/                 # entrypoint único da API (só o main.go)
│   └── appctl/              # entrypoint de CLI, worker ou script
├── config/                  # configuração e leitura das variáveis de ambiente
└── internal/                # nada daqui é importável por outro projeto
    ├── book/                # pacote de domínio: o nome é o negócio
    │   ├── book.go          # entidades puras e as interfaces UseCase e Repository
    │   ├── service.go       # implementação de UseCase: regra de negócio
    │   ├── service_test.go  # testes do domínio com os mocks injetados
    │   ├── mock/            # mocks gerados das interfaces
    │   └── postgres/        # driven adapter: persistência SQL
    │       └── book_storage.go
    ├── http/                # driver adapters de entrada
    │   └── server/          # rotas e handlers HTTP (nome do papel, não da lib)
    │       └── handler.go
    └── event/
        └── kafka/           # consumidores e produtores de mensagem
            └── event.go
```

| Pasta ou arquivo | Pode importar | Não pode importar |
|---|---|---|
| `internal/book/book.go` | `context`, biblioteca padrão | framework, driver de banco, transporte |
| `internal/book/service.go` | o próprio pacote (`UseCase`, `Repository`) | outro domínio, adapter concreto |
| `internal/book/postgres/` | `internal/book`, driver SQL | transporte, outro domínio |
| `internal/http/server/` | `internal/book` (por `UseCase`), a lib HTTP | adapter de banco direto |
| `cmd/api/main.go` | tudo, para montar as dependências | — |
