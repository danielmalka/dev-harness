`Reserve` agora aceita pedir exatamente o saldo: 3 de 3 devolve `nil` e deixa o estoque em 0. A correção está verificada e fica no working tree, sem commit nem push.

**A mudança**
- **Causa:** a guarda em `stock/reserve.go` era `s.Level(sku) <= units`. Agora é `<`, então só um pedido maior que o saldo é recusado.
- **Testes novos** em `stock/reserve_test.go`:
  - `TestReserveTakesExactBalance` (3 de 3);
  - `TestReserveTakesBalanceMinusOne` (2 de 3);
  - `TestReserveRejectsNegativeUnits` (-1 dá erro e o saldo continua 3).
- **Diff:** 2 arquivos, 24 inserções e 1 remoção. `stock/store.go` não mudou.

**Verificação**
- **QA:** os 5 critérios passaram, entre eles `go test`, `go vet` e `go test -race`. Pedir 4 de 3 continua devolvendo `ErrInsufficient`, com o saldo intacto, e `units < 1` continua dando erro.
- **Revisão independente:** aprovada, sem achado bloqueante. O revisor leu o arquivo de teste já com os testes extras do QA.
- **Minha checagem:** rodei `git diff --stat` e `go test ./...` e passou. É uma checagem minha, não substitui o QA.

**Risco que continua aberto:** `Reserve` lê o saldo e depois o remove, com duas travas separadas. Duas reservas simultâneas de 3 com saldo 3 podem passar as duas pela guarda e deixar o saldo em -3. O problema já existia antes desta correção, e eu não o corrigi porque exige uma operação atômica nova no `Store` (uma remoção condicional), o que muda a API. Se o almoxarifado tiver reservas concorrentes, vale tratar isso numa próxima tarefa. Posso fazer, se você quiser.
