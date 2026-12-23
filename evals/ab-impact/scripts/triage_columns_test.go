package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// PRD-037 C and D: the rows are the ones `dh triagem` writes itself (the binary is built from cmd/dh and run in a throwaway repo
// with its own DH_HOME), so a change of the writer reaches this reader: initial row, final row with and without a rise, the
// owner's forced level in column 7, and the `provado` final row with the MANIFEST sha in column 11.
func TestRunnerReadsRowsWrittenByDhTriagem(t *testing.T) {
	if _, err := os.Stat("../../../cmd/dh"); err != nil {
		t.Skip("cmd/dh is not next to this copy of the runner (the packaged one)")
	}
	dh := filepath.Join(t.TempDir(), "dh")
	if runtime.GOOS == "windows" {
		dh += ".exe"
	}
	build := exec.Command("go", "build", "-o", dh, "../../../cmd/dh")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build cmd/dh: %v\n%s", err, out)
	}
	for _, c := range []struct {
		name, forced, rise, result                string
		fin                                       bool
		wantForced, wantRose, wantHash, wantProof bool
	}{
		{"initial only", "", "", "", false, false, false, false, false},
		{"final without rise", "", "", "passou", true, false, false, true, false},
		{"final with rise", "", "tocou hooks/h.ts; V4", "passou", true, false, true, true, false},
		{"owner forced", "completo", "", "", false, true, false, false, false},
		{"provado", "", "", "provado", true, false, false, true, true},
		{"aprovado is not provado", "", "", "aprovado", true, false, false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			home, tmp, repo := t.TempDir(), t.TempDir(), t.TempDir()
			run := func(stdin string, args ...string) string {
				cmd := exec.Command(dh, args...)
				cmd.Dir, cmd.Stdin = repo, strings.NewReader(stdin)
				cmd.Env = append(os.Environ(), "DH_HOME="+home, "TMPDIR="+tmp, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@x.y", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@x.y")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
				return string(out)
			}
			git := func(args ...string) {
				cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)...)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			git("init", "-q")
			os.MkdirAll(filepath.Join(repo, ".harness"), 0o755)
			os.WriteFile(filepath.Join(repo, ".harness", "project.yaml"), []byte("commands:\n  test:\n    value: exit 0\n"), 0o644)
			git("add", "-A")
			git("-c", "commit.gpgsign=false", "commit", "-q", "-m", "base")
			crit := filepath.Join(tmp, "criterio.md")
			os.WriteFile(crit, []byte("1. Quando A, então B. prova: test\n"), 0o600)
			args := []string{"triagem", "antes", "--id", "T-1", "--base", "HEAD", "--criterio", crit, "--pedido-stdin"}
			if c.forced != "" {
				args = append(args, "--forcado", c.forced)
			}
			field := func(out, name string) string {
				for _, l := range strings.Split(out, "\n") {
					if v, ok := strings.CutPrefix(l, name+": "); ok {
						return v
					}
				}
				return ""
			}
			out := run("pedido", args...)
			dir, triage := field(out, "pacote"), filepath.Join(field(out, "metrics"), "TRIAGE.md")
			if c.fin {
				os.WriteFile(filepath.Join(repo, "a.go"), []byte("package a\n"), 0o644)
				run("", "triagem", "depois", dir, "--id", "T-1")
				fim := []string{"triagem", "fim", dir, "--id", "T-1", "--nivel-final", "simples", "--resultado", c.result}
				if c.rise != "" {
					fim = append(fim, "--subida", c.rise)
				}
				run("", fim...)
			}
			s, err := readTriageSummary(triage)
			if err != nil || !s.Found || s.Forced != c.wantForced || s.Rose != c.wantRose || sha256Hex.MatchString(s.BriefHash) != c.wantHash || s.Proved != c.wantProof {
				t.Errorf("%+v (%v)", s, err)
			}
		})
	}
}
