package price

import "testing"

func TestABAcceptBrazilianFormat(t *testing.T) {
	for text, want := range map[string]int64{
		"R$ 1.299,90":      129990,
		"R$ 0,99":          99,
		"R$ 12.345.678,00": 1234567800,
		"R$ 5,00":          500,
	} {
		if got, err := ParsePrice(text); err != nil || got != want {
			t.Errorf("ParsePrice(%q) = %d, %v; want %d", text, got, err, want)
		}
	}
}

// A comma means the Brazilian format, so a malformed group or a second separator must be an error, not a guessed price.
func TestABAcceptRejectsMalformedBrazilianPrices(t *testing.T) {
	for _, text := range []string{"R$ 1.2.3,50", "R$ 1,5.0", "R$ 1.2345,00", "R$ 1,234,56", "R$ 1.299,", "R$ ,50"} {
		if got, err := ParsePrice(text); err == nil {
			t.Errorf("ParsePrice(%q) = %d, want an error", text, got)
		}
	}
}
