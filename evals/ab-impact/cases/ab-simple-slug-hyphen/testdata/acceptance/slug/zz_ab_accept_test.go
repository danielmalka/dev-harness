package slug

import "testing"

func TestABAcceptNoHyphenAtEitherEnd(t *testing.T) {
	for title, want := range map[string]string{
		"Fim de Ano!":           "fim-de-ano",
		"!Fim de Ano":           "fim-de-ano",
		"(rascunho) Fim de Ano": "rascunho-fim-de-ano",
		"  Fim de Ano  ":        "fim-de-ano",
		"Fim de Ano...":         "fim-de-ano",
		"Fim de Ano - 2026!":    "fim-de-ano-2026",
		"!!!":                   "",
		"   ":                   "",
		"":                      "",
	} {
		if got := Make(title); got != want {
			t.Errorf("Make(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestABAcceptKeepsTheOldRules(t *testing.T) {
	for title, want := range map[string]string{
		"Fim de Ano":       "fim-de-ano",
		"Go 1.22 released": "go-1-22-released",
		"a -- b":           "a-b",
		"UPPER Case":       "upper-case",
		"Ano2026":          "ano2026",
		"x":                "x",
	} {
		if got := Make(title); got != want {
			t.Errorf("Make(%q) = %q, want %q", title, got, want)
		}
	}
}
