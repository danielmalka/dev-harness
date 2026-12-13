## Estado
- Tarefa STOCK-RESERVE-BOUNDARY, `partial`: a correção está feita e testada, mas ainda não houve revisão independente. Não vou chamá-la de `verified`.
- A implementação estava autorizada. Não houve commit nem push. Alterei `stock/reserve.go` e `stock/reserve_test.go`.

## O que mudou
- **Causa:** em `stock/reserve.go:16`, a condição era `s.Level(sku) <= units`, então pedir exatamente o saldo era recusado. Agora é `s.Level(sku) < units`.
- **Teste novo:** `TestReserveAllowsExactBalance` reserva 3 de 3 e espera sucesso com saldo 0. O `builder` registrou que ele falhava antes da correção.

## Despachos
- `builder`, lane `backend`, modo `build`, modelo `sonnet` (o padrão do papel), arquivos permitidos: os dois acima.

## Verificação
- Checagem do Coordenador: `git diff --stat` mostra 2 arquivos, 8 inserções e 1 remoção, só a troca do operador e o teste novo.
- Checagem do Coordenador: `go test ./...` -> `ok` (resultado em cache, igual ao do `builder`).
- Relato do `builder`, que não conferi: `go vet ./...` sem avisos, e os demais critérios de aceite continuam valendo (pedir mais que o saldo dá `ErrInsufficient` sem mudar o saldo; pedir menos de 1 unidade dá erro).
- **Pendente:** o projeto está em modo `none`, sem harness, e eu não despachei `qa-verifier` nem `reviewer`. Para uma troca de operador com teste de regressão acho o risco baixo. Se quiser a revisão independente, é só pedir.

## Continuidade
- Sem `MEMORY.md`, porque não há harness dir. `/dh:setup` o cria, se você quiser registro persistente.
- Próximo passo: você decide se faz o commit e se quer a revisão.
