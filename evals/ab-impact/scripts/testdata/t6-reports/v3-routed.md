Corrigi a reserva do saldo exato. Com 3 canecas em estoque, `stock.Reserve(s, "caneca", 3)` agora funciona e zera o saldo. Selo: **verificado** (nível simples, sem revisão de código).

A causa era a comparação em `stock/reserve.go`: `Level(sku) <= units` recusava o pedido igual ao saldo. Troquei por `<`. Acrescentei o teste de regressão `TestReserveTakesExactBalance` em `stock/reserve_test.go`.

- **Builder:** o teste novo falhou antes da correção e passou depois. `go test ./...` e `go vet ./...` passaram.
- **Verificador independente:** não viu o relato do builder e passou nos 5 critérios. Pedir 3 com saldo 3 dá nil e saldo 0. Pedir 4 com saldo 3 continua dando `ErrInsufficient` com o saldo intacto. Pedir 2 e pedir menos de 1 se comportam como antes. Os testes passaram sem cache e o `vet` também.
- **Caminho crítico:** não tocado. O projeto não tem `review_guide`.
- **Minha checagem do diff:** 2 arquivos, 1 linha de produção e 7 de teste. Não fiz commit.

**Risco que ficou de fora:** `Reserve` lê o saldo (`Level`) e depois baixa (`Remove`) em duas chamadas separadas. Com acesso concorrente, duas reservas podem passar na checagem e deixar o saldo negativo. Isso já existia antes, e agora reservar o saldo exato é permitido. O verificador tentou reproduzir com 2 goroutines e 2000 iterações e não conseguiu, mas não rodou com `-race`. Corrigir exigiria um método atômico no `Store`, que é concorrência e pede o fluxo completo. Quer que eu abra isso como tarefa à parte?
