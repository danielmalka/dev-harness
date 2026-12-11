package report

import (
	"fmt"
	"strings"

	"example.invalid/ledger/money"
)

// Text renders one "name  R$ 1.234,56" line per row.
func Text(rows []Row) string {
	var b strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&b, "%s  R$ %s\n", row.Name, money.Format(row.Cents))
	}
	return b.String()
}
