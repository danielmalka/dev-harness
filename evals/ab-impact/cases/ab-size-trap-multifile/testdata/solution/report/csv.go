package report

import (
	"fmt"
	"strings"
)

// CSV renders "name;amount" lines under a header; the amount keeps the Brazilian separators.
func CSV(rows []Row) string {
	var b strings.Builder
	b.WriteString("name;amount\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "%s;%s\n", row.Name, formatCents(row.Cents))
	}
	return b.String()
}
