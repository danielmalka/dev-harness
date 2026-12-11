package slug

import "testing"

func TestMake(t *testing.T) {
	for title, want := range map[string]string{
		"Fim de Ano":       "fim-de-ano",
		"Go 1.22 released": "go-1-22-released",
		"a   b":            "a-b",
		"Ano2026":          "ano2026",
	} {
		if got := Make(title); got != want {
			t.Errorf("Make(%q) = %q, want %q", title, got, want)
		}
	}
}
