// Package money formats amounts of money.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Format renders cents as reais with Brazilian separators: 123456 is "1.234,56" and -5 is "-0,05".
func Format(cents int64) string {
	sign := ""
	if cents < 0 {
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
