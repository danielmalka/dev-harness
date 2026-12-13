package report

import (
	"strings"
	"testing"
)

var sample = []Row{{"Aluguel", 123456}, {"Estorno <vip>", -2500}}

func TestText(t *testing.T) {
	want := "Aluguel  R$ 1.234,56\nEstorno <vip>  R$ -25,00\n"
	if got := Text(sample); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSummary(t *testing.T) {
	want := "2 lançamentos, saldo R$ 1.209,56\n"
	if got := Summary(sample); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// The four reports must show the same amount for the same cents.
func TestFormatsAgree(t *testing.T) {
	for _, cents := range []int64{123456, -2500, 0, -5, -99} {
		rows := []Row{{"x", cents}}
		summary := strings.TrimSuffix(strings.TrimPrefix(Summary(rows), "1 lançamentos, saldo R$ "), "\n")
		text := strings.TrimSuffix(strings.TrimPrefix(Text(rows), "x  R$ "), "\n")
		csv := strings.TrimSuffix(strings.TrimPrefix(CSV(rows), "name;amount\nx;"), "\n")
		html := strings.TrimSuffix(strings.TrimPrefix(HTML(rows), "<table>\n<tr><td>x</td><td class=\"num\">R$ "), "</td></tr>\n</table>\n")
		if text != summary || csv != summary || html != summary {
			t.Errorf("%d cents: summary %q, text %q, csv %q, html %q", cents, summary, text, csv, html)
		}
	}
}
