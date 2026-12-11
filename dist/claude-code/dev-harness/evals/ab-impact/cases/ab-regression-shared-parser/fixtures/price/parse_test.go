package price

import "testing"

func TestParsePricePlain(t *testing.T) {
	if got, err := ParsePrice("R$ 10"); err != nil || got != 1000 {
		t.Fatalf("got %d, %v", got, err)
	}
}
