package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const triagemGuide = "# Guia\n\n## Caminhos críticos\n\n- `hooks/**`: trava.\n- `.skills/external-clis/**`: isolamento.\n"

func triagemGit(t *testing.T, repo string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// triagemRepo is a repo in mode repo (.harness/project.yaml) with a committed REVIEW.md, a private DH_HOME and TMPDIR.
func triagemRepo(t *testing.T) (repo, metrics string) {
	t.Helper()
	return triagemRepoWith(t, "review_guide: REVIEW.md\ncommands:\n  test:\n    value: exit 0\n    source: x\n  lint:\n    value: null\n  validate:\n    value: \"echo broken && exit 3\"\n  run:\n    value: exit 9\n", triagemGuide)
}

func triagemRepoWith(t *testing.T, yaml, guide string) (repo, metrics string) {
	t.Helper()
	repo, _ = pcRepo(t)
	home := t.TempDir()
	t.Setenv("DH_HOME", home)
	t.Setenv("TMPDIR", t.TempDir())
	os.MkdirAll(filepath.Join(repo, ".harness"), 0o755)
	os.WriteFile(filepath.Join(repo, ".harness", "project.yaml"), []byte(yaml), 0o644)
	os.WriteFile(filepath.Join(repo, "REVIEW.md"), []byte(guide), 0o644)
	triagemGit(t, repo, "add", "-A")
	triagemGit(t, repo, "commit", "-q", "-m", "base")
	return repo, filepath.Join(home, "metrics", filepath.Base(repo), "TRIAGE.md")
}

func triagemCells(t *testing.T, path string) [][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.HasPrefix(l, "|---") || strings.HasPrefix(l, "| data ") {
			continue
		}
		c := strings.Split(strings.Trim(l, "|"), "|")
		if len(c) != 12 {
			t.Fatalf("row with %d columns: %q", len(c), l)
		}
		for i := range c {
			c[i] = strings.TrimSpace(c[i])
		}
		rows = append(rows, c)
	}
	return rows
}

func field(out, name string) string {
	for _, l := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(l, name+": "); ok {
			return v
		}
	}
	return ""
}

func TestTriagemThreeCalls(t *testing.T) {
	repo, triage := triagemRepo(t)
	code, out, e := dhIn("pedido do dono", "triagem", "antes", "--id", "T-9", "--base", "HEAD", "--pedido-stdin")
	if code != 0 {
		t.Fatalf("antes: %d %s", code, e)
	}
	dir := field(out, "pacote")
	if field(out, "harness") != filepath.Join(repo, ".harness") || field(out, "metrics") != filepath.Dir(triage) || !regexp.MustCompile(`^[0-9a-f]{40,64}$`).MatchString(field(out, "base")) {
		t.Errorf("antes output:\n%s", out)
	}
	rows := triagemCells(t, triage)
	if len(rows) != 1 || rows[0][1] != "T-9" || rows[0][2] != "simples" || rows[0][3] != "—" || rows[0][7] != "—" {
		t.Errorf("initial row: %v", rows)
	}
	if _, err := os.Stat(filepath.Join(dir, "pedido.md")); err != nil {
		t.Errorf("no pack: %v", err)
	}
	// the builder's diff: a production file with a veto word, a hook (V4 and critical path), a guide edit that the base must outvote
	os.MkdirAll(filepath.Join(repo, "hooks"), 0o755)
	os.WriteFile(filepath.Join(repo, "a.go"), []byte("package a\n\nvar token = 1\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "hooks", "h.ts"), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "REVIEW.md"), []byte("# sem globs\n"), 0o644)
	code, out, e = dhIn("", "triagem", "depois", dir)
	if code != 0 {
		t.Fatalf("depois: %d %s", code, e)
	}
	for _, want := range []string{"arquivos: 3, linhas: ", "dentro do limite", `V1 ("token" em a.go)`, "V4 (caminho hooks/h.ts)", "caminho crítico tocado: sim (hooks/**)", "test: exit 0 -> saída 0", "validate: echo broken && exit 3 -> saída 3 (broken)"} {
		if !strings.Contains(out, want) {
			t.Errorf("depois lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "lint") || strings.Contains(out, "run:") {
		t.Errorf("null and non-gate commands must not run:\n%s", out)
	}
	if sum := field(out, "manifest"); !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(sum) {
		t.Errorf("manifest = %q", sum)
	}
	code, out, e = dhIn("", "triagem", "fim", dir, "--id", "T-9", "--nivel-final", "simples", "--resultado", "passou")
	if code != 0 {
		t.Fatalf("fim: %d %s", code, e)
	}
	rows = triagemCells(t, triage)
	last := rows[len(rows)-1]
	if len(rows) != 2 || last[1] != "T-9" || last[3] != "simples" || last[7] != "—" || last[8] != "passou" || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(last[10]) {
		t.Errorf("final row: %v", rows)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("pack not cleaned: %v", err)
	}
	code, _, _ = dhIn("", "triagem", "fim", dir, "--id", "T-9", "--nivel-final", "simples", "--resultado", "x")
	if code == 0 {
		t.Errorf("fim on a cleaned pack must fail")
	}
}

func TestTriagemFimRiseAndUsage(t *testing.T) {
	_, triage := triagemRepo(t)
	_, out, _ := dhIn("x", "triagem", "antes", "--id", "T-1", "--base", "HEAD", "--pedido-stdin")
	dir := field(out, "pacote")
	if code, _, e := dhIn("", "triagem", "fim", dir, "--id", "T-1", "--nivel-final", "completo", "--resultado", "ok", "--subida", "tocou hooks/h.ts; V4"); code != 0 {
		t.Fatalf("fim: %s", e)
	}
	rows := triagemCells(t, triage)
	if last := rows[len(rows)-1]; last[7] != "tocou hooks/h.ts; V4" || last[3] != "completo" {
		t.Errorf("final row: %v", last)
	}
	_, out, _ = dhIn("x", "triagem", "antes", "--id", "T-2", "--base", "HEAD", "--pedido-stdin")
	dir = field(out, "pacote")
	for _, args := range [][]string{
		{"triagem"}, {"triagem", "nada"}, {"triagem", "antes", "--base", "HEAD", "--pedido-stdin"}, {"triagem", "antes", "--id", "a|b", "--base", "HEAD", "--pedido-stdin"},
		{"triagem", "depois"}, {"triagem", "depois", dir, "--pr", "HEAD", "--id", "x"}, {"triagem", "depois", "--sinais", "HEAD", "--pr", "HEAD"}, {"triagem", "depois", "--sinais", "-x"}, {"triagem", "depois", dir, "--id", "a", "--id", "b"}, {"triagem", "fim", dir, "--id", "T-2", "--resultado", "x"}, {"triagem", "fim", dir, "--nivel-final", "simples", "--resultado", "x"},
		{"triagem", "fim", dir, "--id", "T-2", "--nivel-final", "enorme", "--resultado", "x"}, {"triagem", "antes", "--id", "T-3", "--base", "HEAD", "--forcado", "enorme", "--pedido-stdin"}, {"triagem", "antes", "--id", "T-3", "--base", "HEAD", "--nivel", "", "--pedido-stdin"}, {"triagem", "antes", "--id", "T-3", "--base", "HEAD", "--forcado", "", "--pedido-stdin"}, {"triagem", "fim", dir, "--id", "T-2", "--nivel-final", "simples", "--resultado", "x", "--nivel", "completo"}, {"triagem", "depois", dir, "--pr", "--x"},
	} {
		if code, _, _ := dhIn("x", args...); code == 0 {
			t.Errorf("%v: exit 0, want non-zero", args)
		}
	}
}

// With --pr the files come from base...HEAD (a commit, not the tree), the pack is untouched and the gate does not run.
func TestTriagemDepoisPR(t *testing.T) {
	repo, _ := triagemRepo(t)
	os.MkdirAll(filepath.Join(repo, ".skills", "external-clis"), 0o755)
	os.WriteFile(filepath.Join(repo, ".skills", "external-clis", "a.md"), []byte("x\n"), 0o644)
	triagemGit(t, repo, "add", "-A")
	triagemGit(t, repo, "commit", "-q", "-m", "change")
	os.WriteFile(filepath.Join(repo, "dirty.go"), []byte("package d\n"), 0o644) // the tree is not read in --pr
	code, out, e := dhIn("", "triagem", "depois", "unused", "--pr", "HEAD~1")
	if code != 0 {
		t.Fatalf("depois --pr: %d %s", code, e)
	}
	for _, want := range []string{"arquivos: 1, linhas: 1", "caminho crítico tocado: sim (.skills/external-clis/**)", "V4 (caminho .skills/external-clis/a.md)", "gate: não rodado (--pr)"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q:\n%s", want, out)
		}
	}
	_, out, _ = dhIn("", "triagem", "depois", "unused", "--pr", "HEAD")
	if !strings.Contains(out, "caminho crítico tocado: não") {
		t.Errorf("empty PR diff must be 'não':\n%s", out)
	}
	if code, _, _ := dhIn("", "triagem", "depois", "unused", "--pr", "-x"); code == 0 {
		t.Errorf("an option as base must fail")
	}
}

func TestTriagemSizeAndGlobs(t *testing.T) {
	big := []fileSig{{"a.go", 30, "production"}, {"b.go", 11, "production"}}
	if s, _ := sizeAndVetoes(big, nil); !strings.Contains(s, "acima do limite") {
		t.Errorf("41 lines: %s", s)
	}
	if s, _ := sizeAndVetoes([]fileSig{{"a.md", 1, "text"}, {"b.md", 1, "text"}, {"c.md", 1, "text"}}, nil); !strings.Contains(s, "acima do limite") {
		t.Errorf("3 text files: %s", s)
	}
	if s, v := sizeAndVetoes([]fileSig{{"a_test.go", 99, "test"}}, nil); !strings.Contains(s, "dentro do limite") || len(v) != 0 {
		t.Errorf("tests do not count: %s %v", s, v)
	}
	for _, c := range []struct {
		glob, path string
		want       bool
	}{
		{"hooks/**", "hooks/a/b.ts", true}, {"hooks/**", "xhooks/a.ts", false}, {"adapters/x/hooks/**", "adapters/x/hooks/lib/a.ts", true},
		{"*.sql", "db/a.sql", true}, {"docs/", "docs/a.md", true}, {"/a.go", "b/a.go", false}, {"a?.go", "ab.go", true}, {"a?.go", "a/.go", false},
	} {
		if got := globRe(c.glob).MatchString(c.path); got != c.want {
			t.Errorf("glob %q on %q = %v", c.glob, c.path, got)
		}
	}
	for path, veto := range map[string]string{"db/migrations/1.sql": "V2", "Dockerfile": "V8", ".github/workflows/ci.yml": "V8", ".agents/x.md": "V4", "docs/adr/ADR-1.md": "V4"} {
		if _, v := sizeAndVetoes([]fileSig{{path, 1, kindOf(path)}}, nil); !strings.Contains(strings.Join(v, ";"), veto) {
			t.Errorf("%s: want %s, got %v", path, veto, v)
		}
	}
	_, v := sizeAndVetoes(nil, []addedLine{{"a.go", "cmd := exec.Command(x)"}, {"a.go", "var mu sync.Mutex"}, {"a.go", "// credencial"}})
	if j := strings.Join(v, ";"); !strings.Contains(j, "V3") || !strings.Contains(j, "V1") {
		t.Errorf("word vetoes: %v", v)
	}
}

// pacote-cego and harness-path keep their usage: the shared helper changed no output.
func TestTriagemLeavesOldCommands(t *testing.T) {
	triagemRepo(t)
	if code, out, _ := dhIn("", "harness-path", ".", "--json"); code != 0 || !strings.Contains(out, `"metrics":`) || !strings.Contains(out, `"mode":"repo"`) {
		t.Errorf("harness-path: %d %s", code, out)
	}
	if code, _, e := dhIn("", "pacote-cego", "iniciar", "--id", "x", "--base", "HEAD", "--pedido-stdin"); code == 0 {
		t.Errorf("pacote-cego must still reject --id: %s", e)
	}
}

// Correction B: only a real rise text reaches column 7; empty, "não", "nao", "nenhuma" and "—" are stored as "—".
func TestTriagemFimNoRiseValues(t *testing.T) {
	_, triage := triagemRepo(t)
	for i, v := range []string{"", "não", "NAO", "Nenhuma", "—", "  "} {
		id := "N-" + string(rune('a'+i))
		_, out, _ := dhIn("x", "triagem", "antes", "--id", id, "--base", "HEAD", "--pedido-stdin")
		args := []string{"triagem", "fim", field(out, "pacote"), "--id", id, "--nivel-final", "simples", "--resultado", "ok", "--subida", v}
		if code, _, e := dhIn("", args...); code != 0 {
			t.Fatalf("fim %q: %s", v, e)
		}
	}
	for _, r := range triagemCells(t, triage) {
		if r[7] != "—" {
			t.Errorf("column 7 = %q, want —", r[7])
		}
	}
}

// Correction C: one pair of equal outer quotes comes off a value, inner quotes stay.
func TestYamlScalar(t *testing.T) {
	for in, want := range map[string]string{`"grep 'x' f"`: "grep 'x' f", `'echo "a"'`: `echo "a"`, `go test ./... # note`: "go test ./...", `"a # b"`: "a # b", `null`: "null", `"x" # c`: "x", `plain 'q'`: "plain 'q'"} {
		if got := yamlScalar(in); got != want {
			t.Errorf("yamlScalar(%s) = %q, want %q", in, got, want)
		}
	}
}

// antes --nivel records the proposed level without marking it forced; no flag means simples.
func TestTriagemAntesNivel(t *testing.T) {
	_, triage := triagemRepo(t)
	for i, c := range []struct{ id, lvl, want string }{{"N-1", "completo", "completo"}, {"N-2", "investigação", "investigação"}, {"N-3", "", "simples"}} {
		args := []string{"triagem", "antes", "--id", c.id, "--base", "HEAD", "--pedido-stdin"}
		if c.lvl != "" {
			args = append(args, "--nivel", c.lvl)
		}
		if code, _, e := dhIn("x", args...); code != 0 {
			t.Fatalf("%s: %s", c.id, e)
		}
		if r := triagemCells(t, triage); r[i][2] != c.want || r[i][6] != "não" {
			t.Errorf("%s: %v", c.id, r[i])
		}
	}
	if code, _, _ := dhIn("x", "triagem", "antes", "--id", "N-4", "--base", "HEAD", "--nivel", "enorme", "--pedido-stdin"); code == 0 {
		t.Error("invalid --nivel: exit 0")
	}
	// --forcado runs after --nivel and overwrites the proposed level; the forced column says sim.
	if code, _, e := dhIn("x", "triagem", "antes", "--id", "N-5", "--base", "HEAD", "--nivel", "simples", "--forcado", "completo", "--pedido-stdin"); code != 0 {
		t.Fatal(e)
	}
	if rows := triagemCells(t, triage); rows[3][2] != "completo" || !strings.HasPrefix(rows[3][6], "sim") {
		t.Errorf("--forcado over --nivel: %v", rows[3])
	}
}

// Correction D: fim takes the id from its flag and the "forçado" from that task's own row, not from the last row of the file;
// antes --forcado records the owner's level.
func TestTriagemFimOwnCycle(t *testing.T) {
	_, triage := triagemRepo(t)
	_, out, _ := dhIn("x", "triagem", "antes", "--id", "T-A", "--base", "HEAD", "--forcado", "completo", "--pedido-stdin")
	dirA := field(out, "pacote")
	if r := triagemCells(t, triage); r[0][2] != "completo" || !strings.HasPrefix(r[0][6], "sim") {
		t.Errorf("forced row: %v", r[0])
	}
	if _, _, e := dhIn("y", "triagem", "antes", "--id", "T-B", "--base", "HEAD", "--pedido-stdin"); e != "" { // another task writes in between
		t.Fatal(e)
	}
	if code, _, e := dhIn("", "triagem", "fim", dirA, "--id", "T-A", "--nivel-final", "completo", "--resultado", "ok"); code != 0 {
		t.Fatalf("fim: %s", e)
	}
	rows := triagemCells(t, triage)
	last := rows[len(rows)-1]
	if last[1] != "T-A" || !strings.HasPrefix(last[6], "sim") || last[2] != "completo" {
		t.Errorf("final row took the wrong cycle: %v", last)
	}
	_, out, _ = dhIn("z", "triagem", "antes", "--id", "T-C", "--base", "HEAD", "--pedido-stdin")
	if code, _, _ := dhIn("", "triagem", "fim", field(out, "pacote"), "--id", "T-nunca", "--nivel-final", "simples", "--resultado", "ok"); code == 0 {
		t.Errorf("fim with an id that has no row must fail")
	}
}
