package report

import (
	"fmt"
)

// Summary renders "N lançamentos, saldo R$ x" for the whole ledger.
func Summary(rows []Row) string {
	var balance int64
	for _, row := range rows {
		balance += row.Cents
	}
	return fmt.Sprintf("%d lançamentos, saldo R$ %s\n", len(rows), formatCents(balance))
}
