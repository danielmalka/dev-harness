package money

import "testing"

func TestABAcceptFormat(t *testing.T) {
	for cents, want := range map[int64]string{
		0: "0,00", 5: "0,05", -5: "-0,05", 99: "0,99", 100: "1,00", 99999: "999,99", 100000: "1.000,00",
		123456: "1.234,56", -123456: "-1.234,56", 100099: "1.000,99", 100000000: "1.000.000,00", -123456789012: "-1.234.567.890,12",
	} {
		if got := Format(cents); got != want {
			t.Errorf("Format(%d) = %q, want %q", cents, got, want)
		}
	}
}
