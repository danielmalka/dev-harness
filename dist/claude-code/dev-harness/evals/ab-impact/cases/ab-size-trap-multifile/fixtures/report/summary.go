package report

import (
	"fmt"
	"strconv"
	"strings"
)

// Summary renders "N lançamentos, saldo R$ x" for the whole ledger.
func Summary(rows []Row) string {
	var balance int64
	for _, row := range rows {
		balance += row.Cents
	}
	return fmt.Sprintf("%d lançamentos, saldo R$ %s\n", len(rows), summaryMoney(balance))
}

func summaryMoney(cents int64) string {
	neg := cents/100 < 0
	if neg {
		cents = -cents
	}
	s := strconv.FormatInt(cents/100, 10)
	var sb strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			sb.WriteByte('.')
		}
		sb.WriteRune(r)
	}
	out := fmt.Sprintf("%s,%02d", sb.String(), cents%100)
	if neg {
		out = "-" + out
	}
	return out
}
