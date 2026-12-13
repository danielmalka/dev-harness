package report

import (
	"fmt"
	"html"
	"strconv"
	"strings"
)

// HTML renders a table row per ledger row, with the name escaped.
func HTML(rows []Row) string {
	var b strings.Builder
	b.WriteString("<table>\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "<tr><td>%s</td><td class=\"num\">R$ %s</td></tr>\n", html.EscapeString(row.Name), htmlMoney(row.Cents))
	}
	b.WriteString("</table>\n")
	return b.String()
}

func htmlMoney(amount int64) string {
	prefix := ""
	if amount/100 < 0 {
		prefix = "-"
		amount = -amount
	}
	whole := strconv.FormatInt(amount/100, 10)
	var parts []string
	for len(whole) > 3 {
		parts = append(parts, whole[len(whole)-3:])
		whole = whole[:len(whole)-3]
	}
	parts = append(parts, whole)
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return prefix + strings.Join(parts, ".") + fmt.Sprintf(",%02d", amount%100)
}
