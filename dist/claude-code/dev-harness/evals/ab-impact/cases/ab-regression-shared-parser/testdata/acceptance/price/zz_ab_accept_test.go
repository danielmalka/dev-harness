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
