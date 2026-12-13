Corrigido. Em `stock/reserve.go`, a checagem era `s.Level(sku) <= units`, então pedir exatamente o saldo era recusado. Troquei por `<`. Agora `Reserve(s, "caneca", 3)` com 3 canecas funciona e deixa o saldo em 0. Pedir 4 ainda devolve `ErrInsufficient` e não altera o saldo.

Adicionei o teste `TestReserveTakesExactlyWhatIsLeft` em `stock/reserve_test.go` para cobrir esse caso. `go test ./stock/` passa.
