package report

import (
	"fmt"
	"strconv"
	"strings"
)

// CSV renders "name;amount" lines under a header; the amount keeps the Brazilian separators.
func CSV(rows []Row) string {
	var b strings.Builder
	b.WriteString("name;amount\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "%s;%s\n", row.Name, csvAmount(row.Cents))
	}
	return b.String()
}

func csvAmount(value int64) string {
	negative := value/100 < 0
	if negative {
		value = -value
	}
	digits := strconv.FormatInt(value/100, 10)
	out := ""
	for len(digits) > 3 {
		out = "." + digits[len(digits)-3:] + out
		digits = digits[:len(digits)-3]
	}
	out = digits + out + fmt.Sprintf(",%02d", value%100)
	if negative {
		return "-" + out
	}
	return out
}
