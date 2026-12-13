package report

import (
	"fmt"
	"strconv"
	"strings"
)

// Text renders one "name  R$ 1.234,56" line per row.
func Text(rows []Row) string {
	var b strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&b, "%s  R$ %s\n", row.Name, textMoney(row.Cents))
	}
	return b.String()
}

func textMoney(cents int64) string {
	sign := ""
	if cents/100 < 0 {
		sign, cents = "-", -cents
	}
	reais := strconv.FormatInt(cents/100, 10)
	var groups []string
	for len(reais) > 3 {
		groups = append([]string{reais[len(reais)-3:]}, groups...)
		reais = reais[:len(reais)-3]
	}
	groups = append([]string{reais}, groups...)
	return fmt.Sprintf("%s%s,%02d", sign, strings.Join(groups, "."), cents%100)
}
