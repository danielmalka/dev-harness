package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Real git in a temporary repository; the CLI and tmux are never started.
func TestAbrirWorktree(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"+exeSuffix), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("DH_HOME", t.TempDir())
	t.Setenv("TMUX", "")
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", args, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "one")
	run("branch", "taken")

	var opened string
	oldRun, oldTTY := executarAbrir, terminalInterativo
	t.Cleanup(func() { executarAbrir, terminalInterativo = oldRun, oldTTY })
	executarAbrir = func(dir, _ string, _ []string, _ io.Reader, _, _ io.Writer) (int, error) {
		opened = dir
		return 0, nil
	}

	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(before) })
	abrir := func(cwd, name, answer string, tty bool) (int, string) {
		if err := os.Chdir(cwd); err != nil { // go 1.22: no t.Chdir
			t.Fatal(err)
		}
		opened = ""
		terminalInterativo = func(io.Reader) bool { return tty }
		var errs bytes.Buffer
		code := runAbrir([]string{"claude", "dev", "--worktree", name}, strings.NewReader(answer), io.Discard, &errs)
		return code, errs.String()
	}
	wt := func(name string) string { return filepath.Join(repo, ".worktrees", name) }
	refused := func(name, answer string, tty bool, want string) {
		t.Helper()
		code, errs := abrir(repo, name, answer, tty)
		if code == 0 || opened != "" || !strings.Contains(errs, want) {
			t.Errorf("%s: code %d, opened %q, stderr %q, want %q", name, code, opened, errs, want)
		}
		if _, err := os.Stat(wt(name)); err == nil {
			t.Errorf("%s: worktree was created", name)
		}
	}

	refused("feat", "n\n", true, "Criar .worktrees/feat (branch nova feat, a partir da branch "+run("branch", "--show-current")+")? [s/N]")
	refused("feat", "\n", true, "Criar")
	refused("feat", "", true, "Criar")
	refused("feat", "s\n", false, "nenhuma")
	refused("taken", "s\n", true, "already exists")
	for _, bad := range []string{"..", "-x", "a/b", "_a", ""} {
		if code, _ := abrir(repo, bad, "s\n", true); code == 0 || opened != "" {
			t.Errorf("name %q accepted", bad)
		}
	}

	if code, errs := abrir(repo, "feat", "s\n", true); code != 0 || opened != wt("feat") {
		t.Fatalf("create: code %d, opened %q, stderr %q", code, opened, errs)
	}
	if got := run("-C", wt("feat"), "branch", "--show-current"); got != "feat" {
		t.Errorf("branch = %q", got)
	}
	// From inside a linked worktree: the main checkout holds .worktrees, the new branch starts at this HEAD.
	run("-C", wt("feat"), "commit", "-q", "--allow-empty", "-m", "two")
	if code, errs := abrir(wt("feat"), "next", "s\n", true); code != 0 || opened != wt("next") {
		t.Fatalf("from worktree: code %d, opened %q, stderr %q", code, opened, errs)
	}
	if run("rev-parse", "next") != run("rev-parse", "feat") {
		t.Error("new branch does not start at the current folder HEAD")
	}
	if code, errs := abrir(repo, "feat", "", false); code != 0 || opened != wt("feat") || errs != "" {
		t.Errorf("existing: code %d, opened %q, stderr %q", code, opened, errs)
	}
	// A plain folder, or a stale entry git would prune, is not a worktree.
	if err := os.MkdirAll(wt("plain"), 0o700); err != nil {
		t.Fatal(err)
	}
	run("worktree", "add", "-q", "-b", "stale", wt("stale"))
	if err := os.Remove(filepath.Join(wt("stale"), ".git")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"plain", "stale"} {
		if code, errs := abrir(repo, name, "s\n", true); code == 0 || opened != "" || !strings.Contains(errs, "o git não a lista como worktree") {
			t.Errorf("%s: code %d, opened %q, stderr %q", name, code, opened, errs)
		}
	}
	refused("other", "", false, "(existentes: feat, next)")

	// A worktree reached through a symlink opens, so it is also listed.
	if err := os.Symlink(wt("feat"), wt("link")); err != nil {
		t.Log("no symlinks here:", err)
	} else {
		refused("other", "", false, "(existentes: feat, link, next)")
		if code, errs := abrir(repo, "link", "", false); code != 0 || opened != wt("link") {
			t.Errorf("link: code %d, opened %q, stderr %q", code, opened, errs)
		}
		if err := os.Remove(wt("link")); err != nil {
			t.Fatal(err)
		}
	}

	run("checkout", "-q", "--detach")
	refused("other", "n\n", true, "a partir do commit "+run("rev-parse", "--short", "HEAD")+")? [s/N]")

	opened = ""
	if code := runAbrir([]string{"claude", "dev", "--worktree=feat"}, strings.NewReader(""), io.Discard, io.Discard); code != 0 || opened != wt("feat") {
		t.Errorf("--worktree=feat: code %d, opened %q", code, opened)
	}
	opened = ""
	if code := runAbrir([]string{"claude", "dev", "--worktree="}, strings.NewReader(""), io.Discard, io.Discard); code == 0 || opened != "" {
		t.Errorf("--worktree= accepted: opened %q", opened)
	}

	if code, errs := abrir(t.TempDir(), "feat", "s\n", true); code == 0 || opened != "" || !strings.Contains(errs, "git") {
		t.Errorf("outside a repository: code %d, stderr %q", code, errs)
	}
}
