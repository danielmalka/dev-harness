A correção está feita: `Reserve(s, "caneca", 3)` com 3 em estoque agora devolve `nil` e deixa o saldo em 0. A verificação independente passou nos 5 critérios.

**O que mudou**
- **Código:** em `stock/reserve.go`, o `<=` virou `<`. A reserva só é recusada quando o pedido passa do saldo.
- **Teste:** `TestReserveAcceptsExactBalance`, em `stock/reserve_test.go`, cobre o caso de 3 pedidas com 3 em estoque. O `builder` relatou que ele falhava antes da correção.
- **Verificação:** o `qa-verifier` cego rodou `go test -count=1 ./...` e `go vet ./...`, e os dois passaram. Pedir 4 continua devolvendo `ErrInsufficient` com o saldo intacto, e pedir 2 continua funcionando.
- **Selo:** "verificado (simples)", sem revisão de código.
- **Caminho crítico:** o verificador não conseguiu conferir se a mudança toca um caminho crítico, porque o projeto não tem `review_guide`. O diff mexe só nesses dois arquivos.
- **Registro de triagem:** não gravei o `TRIAGE.md`, porque a pasta de métricas veio vazia.
- **Commit:** não fiz commit.

**Risco que ficou de fora**
- `Reserve` lê o saldo e depois remove em duas chamadas separadas ao `Store`. Duas reservas simultâneas podem passar na checagem e vender acima do estoque.
- O `qa-verifier` tentou reproduzir com 8 goroutines repetidas 200 vezes e não conseguiu. Isso não prova que a corrida não existe, e ele não rodou com `-race`.
- Corrigir exige uma operação atômica em `store.go`, como um `TryRemove`. Isso é mudança de concorrência, que iria pelo fluxo completo. Quer que eu abra esse trabalho?
