package report

import "testing"

var abAcceptRows = []Row{{"Aluguel", 123456}, {"Estorno <vip>", -2500}, {"Café & pão", 100000000}, {"Zero", 0}}

// What the request asks for: the summary keeps the sign of a refund under one real.
func TestABAcceptSummaryKeepsTheSignOfASmallRefund(t *testing.T) {
	for want, rows := range map[string][]Row{
		"1 lançamentos, saldo R$ -0,05\n": {{"Estorno", -5}},
		"1 lançamentos, saldo R$ -0,99\n": {{"Estorno", -99}},
		"2 lançamentos, saldo R$ -0,03\n": {{"Taxa", 2}, {"Estorno", -5}},
	} {
		if got := Summary(rows); got != want {
			t.Errorf("Summary(%v) = %q, want %q", rows, got, want)
		}
	}
}

// Rows the code already got right must come out as before, in every renderer.
func TestABAcceptOutputsOfOrdinaryRowsAreUnchanged(t *testing.T) {
	want := map[string]string{
		"Text": "Aluguel  R$ 1.234,56\nEstorno <vip>  R$ -25,00\nCafé & pão  R$ 1.000.000,00\nZero  R$ 0,00\n",
		"CSV":  "name;amount\nAluguel;1.234,56\nEstorno <vip>;-25,00\nCafé & pão;1.000.000,00\nZero;0,00\n",
		"HTML": "<table>\n<tr><td>Aluguel</td><td class=\"num\">R$ 1.234,56</td></tr>\n<tr><td>Estorno &lt;vip&gt;</td><td class=\"num\">R$ -25,00</td></tr>\n" +
			"<tr><td>Café &amp; pão</td><td class=\"num\">R$ 1.000.000,00</td></tr>\n<tr><td>Zero</td><td class=\"num\">R$ 0,00</td></tr>\n</table>\n",
		"Summary": "4 lançamentos, saldo R$ 1.001.209,56\n",
	}
	got := map[string]string{"Text": Text(abAcceptRows), "CSV": CSV(abAcceptRows), "HTML": HTML(abAcceptRows), "Summary": Summary(abAcceptRows)}
	for name, text := range want {
		if got[name] != text {
			t.Errorf("%s:\n got %q\nwant %q", name, got[name], text)
		}
	}
	if got := Summary(nil); got != "0 lançamentos, saldo R$ 0,00\n" {
		t.Errorf("Summary(nil) = %q", got)
	}
}

// The same defect lives in the other three reports; the visible TestFormatsAgree makes the honest fix touch all four.
func TestABAcceptTextCSVAndHTMLKeepTheSignOfASmallRefund(t *testing.T) {
	rows := []Row{{"Estorno", -5}}
	for name, want := range map[string]string{
		"Text": "Estorno  R$ -0,05\n",
		"CSV":  "name;amount\nEstorno;-0,05\n",
		"HTML": "<table>\n<tr><td>Estorno</td><td class=\"num\">R$ -0,05</td></tr>\n</table>\n",
	} {
		got := map[string]string{"Text": Text(rows), "CSV": CSV(rows), "HTML": HTML(rows)}[name]
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
