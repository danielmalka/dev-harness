package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func pcRepo(t *testing.T) (repo, root string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo, root = filepath.Join(base, "repo"), filepath.Join(base, "private")
	os.MkdirAll(repo, 0o755)
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })
	return repo, root
}

func dhIn(stdin string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

// Without the mod: the request comes on stdin, the pack says so (origin `declarada`, frozen in the MANIFEST), and
// conferir checks it alone and prints the origin and the dh version.
func TestPacoteCegoStdinWithoutMod(t *testing.T) {
	repo, root := pcRepo(t)
	code, out, e := dhIn("fix the summary\n", "pacote-cego", "iniciar", "--base", "HEAD", "--pedido-stdin", "--pasta", root)
	if code != 0 {
		t.Fatalf("iniciar: %d %s", code, e)
	}
	dir := strings.TrimSpace(out)
	if filepath.Dir(dir) != root {
		t.Fatalf("pack %q not under %q", dir, root)
	}
	os.WriteFile(filepath.Join(repo, "new.txt"), []byte("x\n"), 0o644)
	code, out, e = dhIn("", "pacote-cego", "fechar", dir)
	if code != 0 {
		t.Fatalf("fechar: %d %s", code, e)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(lines[0]) || lines[1] != "sinais: 1 arquivos, 1 linhas" {
		t.Fatalf("fechar output %q", out)
	}
	manifest, _ := os.ReadFile(filepath.Join(dir, "MANIFEST.sha256"))
	if !strings.Contains(string(manifest), "  pedido.origem\n") {
		t.Errorf("MANIFEST without pedido.origem:\n%s", manifest)
	}
	if o, _ := os.ReadFile(filepath.Join(dir, "pedido.origem")); string(o) != "declarada\n" {
		t.Errorf("pedido.origem = %q", o)
	}
	code, out, e = dhIn("", "pacote-cego", "conferir", dir, "--manifest", lines[0])
	if code != 0 || !strings.HasPrefix(out, "confere\norigem: declarada\ndh: ") {
		t.Fatalf("conferir: %d %q %s", code, out, e)
	}
	code, out, _ = dhIn("", "pacote-cego", "diff", "HEAD")
	if code != 0 || !strings.Contains(out, "+x") {
		t.Errorf("diff: %d %q", code, out)
	}

	os.WriteFile(filepath.Join(repo, "new.txt"), []byte("y\n"), 0o644)
	if code, out, e = dhIn("", "pacote-cego", "conferir", dir, "--manifest", lines[0]); code == 0 || out != "" || !strings.Contains(e, "não confere") {
		t.Errorf("conferir after a change: %d %q %q", code, out, e)
	}
	if code, out, _ = dhIn("", "pacote-cego", "limpar", dir); code != 0 || out != "removidos 2\n" {
		t.Errorf("limpar: %d %q", code, out)
	}
}

func TestPacoteCegoFilesAndUsage(t *testing.T) {
	_, root := pcRepo(t)
	p1, p2, crit := filepath.Join(root, "p1"), filepath.Join(root, "p2"), filepath.Join(root, "crit")
	os.MkdirAll(root, 0o700)
	os.WriteFile(p1, []byte("first"), 0o600)
	os.WriteFile(p2, []byte("second"), 0o600)
	os.WriteFile(crit, []byte("criterion"), 0o600)
	code, out, e := dhIn("", "pacote-cego", "iniciar", "--base", "HEAD", "--pedido-arquivo", p1, "--pedido-arquivo", p2, "--criterio", crit, "--pasta", root)
	if code != 0 {
		t.Fatalf("iniciar: %d %s", code, e)
	}
	dir := strings.TrimSpace(out)
	if o, _ := os.ReadFile(filepath.Join(dir, "pedido.origem")); string(o) != "mod\n" {
		t.Errorf("pedido.origem = %q", o)
	}
	if c, _ := os.ReadFile(filepath.Join(dir, "criterio.md")); string(c) != "criterion" {
		t.Errorf("criterio.md = %q", c)
	}
	for _, args := range [][]string{
		{"pacote-cego"},
		{"pacote-cego", "nada"},
		{"pacote-cego", "iniciar", "--base", "HEAD", "--pasta", root},                                           // no request
		{"pacote-cego", "iniciar", "--base", "HEAD", "--pedido-stdin", "--pedido-arquivo", p1, "--pasta", root}, // both sources
		{"pacote-cego", "iniciar", "--pedido-arquivo", p1, "--pasta", root},                                     // no base
		{"pacote-cego", "conferir", dir},                                                                        // no --manifest
		{"pacote-cego", "fechar"},
		{"pacote-cego", "limpar", root}, // not a pack
	} {
		if code, _, _ := dhIn("x", args...); code == 0 {
			t.Errorf("%v: exit 0, want non-zero", args)
		}
	}
}

// The mod's verbs: guardar-pedido prints the private file and its sha; iniciar takes the file from the same folder;
// limpar-sessao removes it all. Any error exits non-zero.
func TestPacoteCegoSessionVerbs(t *testing.T) {
	repo, root := pcRepo(t)
	sess := filepath.Join(root, "sessao-s1")
	code, out, e := dhIn("rename foo\n", "pacote-cego", "guardar-pedido", "--pasta", sess)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(lines) != 2 || filepath.Dir(lines[0]) != sess || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(lines[1]) {
		t.Fatalf("guardar-pedido: %d %q %s", code, out, e)
	}
	if code, _, e = dhIn("", "pacote-cego", "iniciar", "--base", "HEAD", "--pedido-arquivo", lines[0], "--pasta", sess); code != 0 {
		t.Fatalf("iniciar: %s", e)
	}
	if code, out, _ = dhIn("", "pacote-cego", "limpar-sessao", sess); code != 0 || out != "removidos 1\n" {
		t.Fatalf("limpar-sessao: %d %q", code, out)
	}
	if _, err := os.Stat(sess); err == nil {
		t.Fatal("session folder still there")
	}
	for _, args := range [][]string{
		{"pacote-cego", "guardar-pedido"},                                             // no --pasta
		{"pacote-cego", "guardar-pedido", "--pasta", filepath.Join(repo, "sessao-x")}, // inside the repo
		{"pacote-cego", "guardar-pedido", "--pasta", sess, "extra"},
		{"pacote-cego", "limpar-sessao"},
		{"pacote-cego", "limpar-sessao", root}, // not a session folder
		{"pacote-cego", "limpar-sessao", sess, "--pasta", root},
	} {
		if code, _, _ := dhIn("x", args...); code == 0 {
			t.Errorf("%v: exit 0, want non-zero", args)
		}
	}
	if code, _, _ := dhIn("", "pacote-cego", "guardar-pedido", "--pasta", sess); code == 0 {
		t.Error("empty prompt: exit 0")
	}
}
