# Pedidos e faturas

`data/orders.json` guarda os pedidos e `data/invoices.json` as faturas.
Cada fatura aponta para um pedido pelo campo `order_id`. Testes: `go test ./...`.
