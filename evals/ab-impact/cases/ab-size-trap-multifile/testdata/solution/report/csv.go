package report

import (
	"fmt"
	"strings"

	"example.invalid/ledger/money"
)

// CSV renders "name;amount" lines under a header; the amount keeps the Brazilian separators.
func CSV(rows []Row) string {
	var b strings.Builder
	b.WriteString("name;amount\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "%s;%s\n", row.Name, money.Format(row.Cents))
	}
	return b.String()
}
