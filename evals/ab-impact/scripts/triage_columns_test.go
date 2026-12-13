package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// Pilot 3 (12/12) wrote "não" in the "subida pós-diff" column of runs that never rose, and the runner counted them as risen.
func TestRiseColumnReadsNoRiseSpellings(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		cell string
		rose bool
	}{
		{"—", false}, {"não", false}, {"Não", false}, {"NÃO", false}, {"nao", false}, {" não ", false}, {"", false},
		{"sim, passou de 40 linhas", true}, {"subiu: tocou internal/auth", true},
	} {
		summary, err := readTriageSummary(abTriageLog(t, dir, "não", c.cell, "—"))
		if err != nil || summary.Rose != c.rose {
			t.Errorf("subida pós-diff %q: Rose=%v, want %v (%v)", c.cell, summary.Rose, c.rose, err)
		}
	}
}

func briefHash(brief string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(brief))) }

// A hash cell that is not a sha256 is a coordinator format slip, not a leak: pilot 3 wrote "—" and "469dd86f (sha do diff)".
func TestBriefHashWithoutSha256FormatIsInvalidFormatNotLeak(t *testing.T) {
	dir := t.TempDir()
	for _, cell := range []string{"—", "", "469dd86f (sha do diff)", "469dd86f", strings.Repeat("g", 64), briefHash(goodBrief) + "0"} {
		summary, _ := readTriageSummary(abTriageLog(t, dir, "não", "—", cell))
		audit := auditBrief([]string{goodBrief}, summary)
		if audit.Leak != "" {
			t.Errorf("hash cell %q reported as leak: %q", cell, audit.Leak)
		}
		cellText := leakCell([]runScore{{Audit: audit}})
		if !strings.Contains(cellText, "0 vazamento(s) em 0 auditada(s)") || !strings.Contains(cellText, "1 com hash do brief em formato inválido") {
			t.Errorf("hash cell %q: %s", cell, cellText)
		}
	}
}

// A well-formed hash that is not the hash of any brief of the trace is the real leak signal.
func TestBriefHashThatDoesNotMatchIsLeak(t *testing.T) {
	summary, _ := readTriageSummary(abTriageLog(t, t.TempDir(), "não", "—", briefHash("outro texto")))
	audit := auditBrief([]string{goodBrief}, summary)
	if audit.Leak == "" || !audit.Audited {
		t.Fatalf("a hash that differs must be a leak: %+v", audit)
	}
	if cell := leakCell([]runScore{{Audit: audit}}); !strings.Contains(cell, "1 vazamento(s) em 1 auditada(s)") || !strings.Contains(cell, "0 com hash do brief em formato inválido") {
		t.Fatal(cell)
	}
}

// The same hash, in either letter case and with the newline a heredoc adds, is the brief the verifier got.
func TestBriefHashThatMatchesIsClean(t *testing.T) {
	for _, hash := range []string{briefHash(goodBrief), strings.ToUpper(briefHash(goodBrief)), briefHash(strings.TrimSpace(goodBrief))} {
		summary, _ := readTriageSummary(abTriageLog(t, t.TempDir(), "não", "—", hash))
		audit := auditBrief([]string{goodBrief}, summary)
		if !audit.Audited || audit.Leak != "" {
			t.Errorf("hash %s: %+v", hash, audit)
		}
		if cell := leakCell([]runScore{{Audit: audit}}); !strings.Contains(cell, "0 vazamento(s) em 1 auditada(s)") {
			t.Errorf("%s", cell)
		}
	}
}
