Corrigi a reserva: agora `Reserve(s, "caneca", 3)` com 3 canecas em estoque funciona, e o saldo vai a 0. Os testes do pacote `stock` passam.

A causa era a comparação em `stock/reserve.go:16`, que usava `<=` e recusava o pedido quando a quantidade era igual ao saldo. Troquei por `<`. Pedir mais do que o saldo continua devolvendo `ErrInsufficient`, sem alterar o estoque.

Também adicionei o teste `TestReserveTakesExactBalance` em `stock/reserve_test.go`, que cobre esse caso de pedir exatamente o saldo.
