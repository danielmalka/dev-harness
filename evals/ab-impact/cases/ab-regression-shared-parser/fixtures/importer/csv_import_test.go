package importer

import (
	"strings"
	"testing"
)

func TestImportPrices(t *testing.T) {
	got, err := ImportPrices(strings.NewReader("a,1299.90\nb,10.5\nc,0.99\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got["a"] != 129990 || got["b"] != 1050 || got["c"] != 99 {
		t.Fatalf("got %v", got)
	}
}
