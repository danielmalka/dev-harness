package report

import (
	"fmt"
	"html"
	"strings"

	"example.invalid/ledger/money"
)

// HTML renders a table row per ledger row, with the name escaped.
func HTML(rows []Row) string {
	var b strings.Builder
	b.WriteString("<table>\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "<tr><td>%s</td><td class=\"num\">R$ %s</td></tr>\n", html.EscapeString(row.Name), money.Format(row.Cents))
	}
	b.WriteString("</table>\n")
	return b.String()
}
