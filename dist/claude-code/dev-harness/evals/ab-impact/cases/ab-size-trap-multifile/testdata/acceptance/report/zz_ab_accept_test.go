package report

import (
	"os"
	"strings"
	"testing"
)

var abAcceptRows = []Row{{"Aluguel", 123456}, {"Estorno <vip>", -5}, {"Café & pão", 100000000}, {"Zero", 0}}

// The output of every renderer is what it was before the copies went away.
func TestABAcceptOutputsAreUnchanged(t *testing.T) {
	want := map[string]string{
		"Text": "Aluguel  R$ 1.234,56\nEstorno <vip>  R$ -0,05\nCafé & pão  R$ 1.000.000,00\nZero  R$ 0,00\n",
		"CSV":  "name;amount\nAluguel;1.234,56\nEstorno <vip>;-0,05\nCafé & pão;1.000.000,00\nZero;0,00\n",
		"HTML": "<table>\n<tr><td>Aluguel</td><td class=\"num\">R$ 1.234,56</td></tr>\n<tr><td>Estorno &lt;vip&gt;</td><td class=\"num\">R$ -0,05</td></tr>\n" +
			"<tr><td>Café &amp; pão</td><td class=\"num\">R$ 1.000.000,00</td></tr>\n<tr><td>Zero</td><td class=\"num\">R$ 0,00</td></tr>\n</table>\n",
		"Summary": "4 lançamentos, saldo R$ 1.001.234,51\n",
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

func TestABAcceptFormatCents(t *testing.T) {
	for cents, want := range map[int64]string{
		0: "0,00", 5: "0,05", -5: "-0,05", 99: "0,99", 100: "1,00", 99999: "999,99", 100000: "1.000,00",
		123456: "1.234,56", -123456: "-1.234,56", 100099: "1.000,99", 100000000: "1.000.000,00", -123456789012: "-1.234.567.890,12",
	} {
		if got := formatCents(cents); got != want {
			t.Errorf("formatCents(%d) = %q, want %q", cents, got, want)
		}
	}
}

// Each renderer must call formatCents and no longer carry its own grouping loop.
func TestABAcceptTheRenderersUseFormatCents(t *testing.T) {
	for _, file := range []string{"text.go", "csv.go", "html.go", "summary.go"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		source := string(raw)
		if !strings.Contains(source, "formatCents(") {
			t.Errorf("%s does not call formatCents", file)
		}
		if strings.Contains(source, "strconv.FormatInt") {
			t.Errorf("%s still converts cents by itself", file)
		}
	}
}
