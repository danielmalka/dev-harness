package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func dh(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(""), &out, &errb)
	return code, out.String(), errb.String()
}

func env(t *testing.T) (home, repo string) {
	base := t.TempDir()
	home = filepath.Join(base, "nothere", "h") // nonexistent
	t.Setenv("DH_HOME", home)
	repo = filepath.Join(base, "repo")
	os.MkdirAll(repo, 0o755)
	return
}

func TestHarnessPathCreatesHomeAndReportsNone(t *testing.T) {
	home, repo := env(t)
	code, out, _ := dh(t, "harness-path", "--json", repo)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var got struct {
		Mode, Dir string
		Defaults  map[string]string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err, out)
	}
	if got.Mode != "none" || got.Dir != "" || len(got.Defaults) != 3 {
		t.Errorf("%+v", got)
	}
	if _, err := os.Stat(filepath.Join(home, "sessions")); err != nil {
		t.Error("sessions missing")
	}
	if entries, _ := os.ReadDir(repo); len(entries) != 0 {
		t.Error("repo touched")
	}
	code, out, _ = dh(t, "harness-path", repo)
	if code != 0 || out != "mode: none\n" {
		t.Errorf("text: %d %q", code, out)
	}
	if code, _, _ := dh(t, "harness-path", filepath.Join(repo, "missing")); code != 1 {
		t.Error("missing dir should exit 1")
	}
}

func TestDefaultsVerbatimAndRegistryNotWritten(t *testing.T) {
	home, repo := env(t)
	dh(t, "harness-path", repo)
	cfg := "language: pt-br\nmode: global\nreviewers:\n  code:\n    - claude\nprojects:\n"
	p := filepath.Join(home, "config.yaml")
	os.WriteFile(p, []byte(cfg), 0o600)
	_, out, _ := dh(t, "harness-path", "--json", repo)
	var got struct{ Defaults map[string]string }
	json.Unmarshal([]byte(out), &got)
	if _, has := got.Defaults["language"]; has || got.Defaults["mode"] != "global" ||
		got.Defaults["reviewers"] != "reviewers:\n  code:\n    - claude" {
		t.Errorf("%v", got.Defaults)
	}
	if b, _ := os.ReadFile(p); string(b) != cfg {
		t.Error("config rewritten")
	}
}

func TestLinkProjectsAndZeroTrace(t *testing.T) {
	home, repo := env(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	if b, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Skip(string(b))
	}
	code, out, _ := dh(t, "link", "--json", repo)
	want := filepath.Join(home, "projects", "repo")
	var r struct{ Mode, Dir string }
	json.Unmarshal([]byte(out), &r)
	if code != 0 || r.Mode != "global" || r.Dir != want {
		t.Fatalf("%d %s", code, out)
	}
	st, _ := exec.Command("git", "-C", repo, "status", "--porcelain", "-uall").Output()
	if len(st) != 0 {
		t.Errorf("git status not empty: %s", st)
	}
	if _, err := os.Stat(filepath.Join(repo, ".harness")); err == nil {
		t.Error(".harness created")
	}
	_, out, _ = dh(t, "projects", "--json")
	var ps []map[string]string
	json.Unmarshal([]byte(out), &ps)
	if len(ps) != 1 || ps[0]["name"] != "repo" || ps[0]["mode"] != "global" || ps[0]["harness"] != want || ps[0]["path"] != repo {
		t.Errorf("%v", ps)
	}
	_, out, _ = dh(t, "projects")
	if out != "repo\tglobal\t"+repo+"\t"+want+"\n" {
		t.Errorf("text %q", out)
	}
	code, out, _ = dh(t, "link", "--off", repo)
	if code != 0 || out != "mode: none\n" {
		t.Errorf("off: %d %q", code, out)
	}
	if _, out, _ = dh(t, "projects", "--json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("after off: %q", out)
	}
}

func TestProjectsEmptyWithoutConfig(t *testing.T) {
	env(t)
	code, out, _ := dh(t, "projects", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Errorf("%d %q", code, out)
	}
}

func TestLinkCollisionExitsOne(t *testing.T) {
	_, repo := env(t)
	other := filepath.Join(t.TempDir(), "repo")
	os.MkdirAll(other, 0o755)
	if code, _, _ := dh(t, "link", repo); code != 0 {
		t.Fatal("first link")
	}
	code, _, e := dh(t, "link", other)
	if code != 1 || !strings.Contains(e, "nome explícito") {
		t.Errorf("%d %q", code, e)
	}
	if code, _, _ := dh(t, "link", "other-name", other); code != 0 {
		t.Error("explicit name should work")
	}
}

// Card 374, F2: the public subcommands come first, the internal ones after "internos:"; event and statusline are gone.
func TestUsageSplitsPublicAndInternal(t *testing.T) {
	_, _, e := dh(t)
	public, internal, ok := strings.Cut(e, "; internos: ")
	if !ok {
		t.Fatalf("usage without the internal part: %q", e)
	}
	for _, c := range []string{"memory", "facts check", "snapshot prune", "doctor", "harness-path", "link", "projects", "config"} {
		if !strings.Contains(public, c) {
			t.Errorf("public usage lacks %s: %q", c, public)
		}
	}
	for _, c := range []string{"validate", "build", "subagents"} {
		if strings.Contains(public, c) || !strings.Contains(internal, c) {
			t.Errorf("%s must be listed only as internal: %q", c, e)
		}
	}
	for _, gone := range []string{"event", "statusline"} {
		if strings.Contains(e, gone) {
			t.Errorf("usage still lists %s: %q", gone, e)
		}
		if code, _, se := dh(t, "snapshot", gone); code != 1 || !strings.Contains(se, "subcomando de snapshot desconhecido: "+gone) {
			t.Errorf("dh snapshot %s: %d %q", gone, code, se)
		}
	}
}

func TestUsageListsNewCommands(t *testing.T) {
	_, _, e := dh(t)
	for _, c := range []string{"harness-path", "link", "projects"} {
		if !strings.Contains(e, c) {
			t.Errorf("usage lacks %s", c)
		}
	}
}

func TestHarnessPathPdocsField(t *testing.T) {
	home, repo := env(t)
	get := func() (mode, dir, pdocs string) {
		code, out, _ := dh(t, "harness-path", "--json", repo)
		var g struct{ Mode, Dir, Pdocs string }
		if code != 0 || json.Unmarshal([]byte(out), &g) != nil {
			t.Fatalf("%d %q", code, out)
		}
		return g.Mode, g.Dir, g.Pdocs
	}
	if m, d, p := get(); m != "none" || d != "" || p != "" {
		t.Errorf("unregistered: %s %q %q", m, d, p)
	}
	name := "proj"
	if c, _, e := dh(t, "link", name, repo); c != 0 {
		t.Fatal(e)
	}
	want := filepath.Join(home, "projects", name, "pdocs")
	if m, _, p := get(); m != "global" || p != want {
		t.Errorf("global: %s %q want %q", m, p, want)
	}
	os.MkdirAll(filepath.Join(repo, ".harness"), 0o755)
	if m, d, p := get(); m != "repo" || p != want || d != filepath.Join(repo, ".harness") {
		t.Errorf("repo: %s %q %q", m, d, p)
	}
	if _, out, _ := dh(t, "harness-path", repo); strings.Contains(out, "pdocs") {
		t.Errorf("text output has pdocs: %q", out)
	}
	if _, out, _ := dh(t, "link", "--json", repo); strings.Contains(out, "pdocs") {
		t.Errorf("link --json has pdocs: %q", out)
	}
}

// docs/contrato.md section 2: metrics is <home>/metrics/<name>, from the registered name or else the basename of the main
// checkout, and a linked worktree shares the main checkout's folder.
func TestHarnessPathMetricsField(t *testing.T) {
	home, _ := env(t)
	main, wt, _ := fakeWT(t)
	basename := filepath.Join(home, "metrics", "main")
	if g := hp(t, main); g.Metrics != basename {
		t.Errorf("unregistered: %q want %q", g.Metrics, basename)
	}
	if g := hp(t, wt); g.Metrics != basename {
		t.Errorf("unregistered worktree: %q want %q", g.Metrics, basename)
	}
	if c, _, e := dh(t, "link", "proj", main); c != 0 {
		t.Fatal(e)
	}
	registered := filepath.Join(home, "metrics", "proj")
	if g := hp(t, main); g.Metrics != registered {
		t.Errorf("registered: %q want %q", g.Metrics, registered)
	}
	if g := hp(t, wt); g.Metrics != registered {
		t.Errorf("registered worktree: %q want %q", g.Metrics, registered)
	}
	if _, err := os.Stat(registered); err == nil {
		t.Error("harness-path created the metrics folder")
	}
	if _, out, _ := dh(t, "harness-path", main); strings.Contains(out, "metrics") {
		t.Errorf("text output has metrics: %q", out)
	}
}

func TestConfigCommand(t *testing.T) {
	env(t)
	code, out, _ := dh(t, "config")
	if code != 0 || out != "mode: \nworktree: \nai_mention_guard: off\n" {
		t.Fatalf("empty: %d %q", code, out)
	}
	for _, a := range [][]string{{"mode", "global"}, {"worktree", "always"}} {
		if code, _, e := dh(t, "config", "set", a[0], a[1]); code != 0 {
			t.Fatalf("set %v: %s", a, e)
		}
	}
	if _, out, _ = dh(t, "config"); out != "mode: global\nworktree: always\nai_mention_guard: off\n" {
		t.Errorf("text: %q", out)
	}
	if _, out, _ = dh(t, "config", "--json"); out != `{"mode":"global","worktree":"always","ai_mention_guard":"off"}`+"\n" {
		t.Errorf("json: %q", out)
	}
	if code, _, e := dh(t, "config", "set", "ai_mention_guard", "on"); code != 0 {
		t.Fatalf("set guard: %s", e)
	}
	if _, out, _ = dh(t, "config", "--json"); out != `{"mode":"global","worktree":"always","ai_mention_guard":"on"}`+"\n" {
		t.Errorf("guard json: %q", out)
	}
	if code, _, e := dh(t, "config", "set", "ai_mention_guard", "yes"); code != 1 || e == "" {
		t.Errorf("invalid guard: %d %q", code, e)
	}
	if code, _, _ := dh(t, "config", "unset", "ai_mention_guard"); code != 0 {
		t.Error("unset guard")
	}
	if code, _, e := dh(t, "config", "set", "mode", "foo"); code != 1 || e == "" {
		t.Errorf("invalid: %d %q", code, e)
	}
	if code, _, _ := dh(t, "config", "unset", "worktree"); code != 0 {
		t.Error("unset")
	}
	if _, out, _ = dh(t, "config"); out != "mode: global\nworktree: \nai_mention_guard: off\n" {
		t.Errorf("after unset: %q", out)
	}
}

// ADR-011: `dh config set language <value>` exits non-zero with the SAME message as any unknown key (only the key name changes); `dh config` lists the key neither in text
// nor in JSON; and a legacy `language` line in config.yaml is read, ignored and not rewritten by a `config set` of another key.
func TestConfigSetLanguageIsUnknownKeyLikeFoo(t *testing.T) {
	home, _ := env(t)
	codeLang, _, errLang := dh(t, "config", "set", "language", "en")
	codeFoo, _, errFoo := dh(t, "config", "set", "foo", "x")
	if codeLang == 0 || codeLang != codeFoo {
		t.Fatalf("exit: language=%d foo=%d", codeLang, codeFoo)
	}
	if strings.Replace(errLang, `"language"`, `"foo"`, 1) != errFoo || !strings.Contains(errLang, `chave desconhecida "language" (mode, worktree, ai_mention_guard)`) {
		t.Errorf("mensagens:\n  language: %q\n  foo:      %q", errLang, errFoo)
	}
	if code, _, e := dh(t, "config", "unset", "language"); code == 0 || !strings.Contains(e, "chave desconhecida") {
		t.Errorf("unset language: %d %q", code, e)
	}
	p := filepath.Join(home, "config.yaml")
	os.WriteFile(p, []byte("# meu\nlanguage: en\nmode: global\n"), 0o600)
	if code, out, _ := dh(t, "config", "--json"); code != 0 || strings.Contains(out, "language") {
		t.Errorf("config --json: %d %q", code, out)
	}
	if code, out, _ := dh(t, "config"); code != 0 || strings.Contains(out, "language") {
		t.Errorf("config: %d %q", code, out)
	}
	if code, _, e := dh(t, "config", "set", "mode", "repo"); code != 0 {
		t.Fatalf("set mode: %s", e)
	}
	if b, _ := os.ReadFile(p); string(b) != "# meu\nlanguage: en\nmode: repo\nprojects:\n" { // o `projects:` vazio é o que todo SaveConfig acrescenta quando falta
		t.Errorf("a linha antiga não foi preservada: %q", b)
	}
}

// docs/contrato.md section 2: dh link warns only when the mode is none, i.e. projects/<name>/ has pdocs/ and none of the six
// markers (PRD-017 R2). An empty project folder, including the one dh link creates, counts as harness: global, no warning.
func TestLinkWarningOnlyForPdocsOnlyFolder(t *testing.T) {
	for _, tc := range []struct {
		name, mode  string
		pdocs, warn bool
	}{
		{"empty folder", "global", false, false},
		{"pdocs only", "none", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, repo := env(t)
			if tc.pdocs {
				if err := os.MkdirAll(filepath.Join(home, "projects", "amostra", "pdocs"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			code, out, e := dh(t, "link", "amostra", repo, "--json")
			var r struct{ Mode string }
			if err := json.Unmarshal([]byte(out), &r); err != nil || code != 0 || r.Mode != tc.mode {
				t.Fatalf("exit %d, mode %q, want 0 and %q (%v, %q)", code, r.Mode, tc.mode, err, out)
			}
			if !tc.warn {
				if e != "" {
					t.Errorf("unexpected stderr: %q", e)
				}
			} else if !strings.Contains(e, "marcador de harness") || !strings.Contains(e, "project.yaml") || !strings.Contains(e, "/dh:setup") {
				t.Errorf("missing warning: %q", e)
			}
		})
	}
}

// ADR-016: a config.yaml from before 0.56.0 still has `dashboard:` with `sprites:`. `dh config` reads it without
// breaking (exit 0, same output as without the block), warns once on stderr, and a `config set` of another key
// keeps the block; `dh config set dashboard.sprites` is an unknown key.
func TestConfigReadsLegacyDashboardSpritesWithWarning(t *testing.T) {
	home, _ := env(t)
	p := filepath.Join(home, "config.yaml")
	legacy := "mode: global\ndashboard:\n  sprites: \"/old/sprites\"\nprojects:\n"
	os.MkdirAll(home, 0o755)
	os.WriteFile(p, []byte(legacy), 0o600)
	code, out, e := dh(t, "config")
	if code != 0 || out != "mode: global\nworktree: \nai_mention_guard: off\n" {
		t.Fatalf("legacy config: %d %q %q", code, out, e)
	}
	if !strings.Contains(e, "aviso: `dashboard.sprites` não existe mais e é ignorada") || !strings.Contains(e, p) {
		t.Errorf("warning: %q", e)
	}
	if code, out, _ := dh(t, "config", "--json"); code != 0 || out != `{"mode":"global","worktree":"on-request","ai_mention_guard":"off"}`+"\n" {
		t.Errorf("json: %d %q", code, out)
	}
	if code, _, e := dh(t, "config", "set", "worktree", "always"); code != 0 {
		t.Fatalf("set worktree: %s", e)
	}
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), "dashboard:\n  sprites: \"/old/sprites\"\n") {
		t.Errorf("legacy block lost:\n%s", b)
	}
	if code, _, e := dh(t, "config", "set", "dashboard.sprites", "/tmp"); code == 0 || !strings.Contains(e, `chave desconhecida "dashboard.sprites"`) {
		t.Errorf("set dashboard.sprites: %d %q", code, e)
	}
	os.WriteFile(p, []byte("mode: repo\n"), 0o600)
	if _, _, e := dh(t, "config"); strings.Contains(e, "dashboard") {
		t.Errorf("no legacy block, no warning: %q", e)
	}
}

// docs/contrato.md section 2: global is <home>/projects/<name> in repo and global modes (also from a linked worktree),
// "" in none mode, and the folder is never created.
func TestHarnessPathGlobalField(t *testing.T) {
	home, _ := env(t)
	main, wt, _ := fakeWT(t)
	if g := hp(t, main); g.Mode != "none" || g.Global != "" {
		t.Errorf("none: %s %q", g.Mode, g.Global)
	}
	if c, _, e := dh(t, "link", "proj", main); c != 0 {
		t.Fatal(e)
	}
	want := filepath.Join(home, "projects", "proj")
	if g := hp(t, main); g.Mode != "global" || g.Global != want || g.Global != g.Dir {
		t.Errorf("global: %s %q dir %q", g.Mode, g.Global, g.Dir)
	}
	os.MkdirAll(filepath.Join(main, ".harness"), 0o755)
	before := hp(t, main)
	if before.Mode != "repo" || before.Global != want || before.Dir != filepath.Join(main, ".harness") {
		t.Errorf("repo: %s %q dir %q", before.Mode, before.Global, before.Dir)
	}
	if g := hp(t, wt); g.Global != want || g.LinkedWorktree == nil {
		t.Errorf("worktree: %q linked %v", g.Global, g.LinkedWorktree)
	}
	os.RemoveAll(want)
	hp(t, main)
	if _, err := os.Stat(want); err == nil {
		t.Error("harness-path created the global folder")
	}
}

// PRD-040 R6-R8: global is "" for an unregistered repo and for an invalid registered name, the other keys keep
// their names, and the <home> tree is the same before and after harness-path.
func TestHarnessPathGlobalEmptyAndKeys(t *testing.T) {
	home, repo := env(t)
	os.MkdirAll(filepath.Join(repo, ".harness"), 0o755)
	snap := func() string {
		var s []string
		filepath.Walk(home, func(p string, _ os.FileInfo, _ error) error { s = append(s, p); return nil })
		return strings.Join(s, "\n")
	}
	g := hp(t, repo)
	if g.Mode != "repo" || g.Global != "" {
		t.Errorf("unregistered repo: %s %q", g.Mode, g.Global)
	}
	for _, k := range []string{"mode", "dir", "pdocs", "global", "metrics", "defaults", "linked_worktree"} {
		if _, ok := g.raw[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
	if len(g.raw) != 7 {
		t.Errorf("unexpected key set: %d keys", len(g.raw))
	}
	cfg := filepath.Join(home, "config.yaml")
	os.WriteFile(cfg, []byte("mode: repo\nprojects:\n  "+strconv.Quote(repo)+": ../x\n"), 0o600)
	before := snap()
	if g := hp(t, repo); g.Global != "" || g.Pdocs != "" {
		t.Errorf("invalid name: global %q pdocs %q", g.Global, g.Pdocs)
	}
	if after := snap(); after != before {
		t.Errorf("home tree changed:\n%s\n--\n%s", before, after)
	}
}

// PRD-040 R9: a global folder with only mocks/ or local.yaml is not a harness: dh link reports mode none and the
// missing-marker warning, as for pdocs-only (PRD-017 R2).
func TestLinkMocksOrLocalYamlOnlyIsNotHarness(t *testing.T) {
	for _, item := range []string{"mocks/", "local.yaml"} {
		home, repo := env(t)
		d := filepath.Join(home, "projects", "amostra")
		os.MkdirAll(d, 0o755)
		if strings.HasSuffix(item, "/") {
			os.MkdirAll(filepath.Join(d, item), 0o755)
		} else {
			os.WriteFile(filepath.Join(d, item), []byte("x\n"), 0o644)
		}
		code, out, e := dh(t, "link", "amostra", repo, "--json")
		var r struct{ Mode string }
		if err := json.Unmarshal([]byte(out), &r); err != nil || code != 0 || r.Mode != "none" {
			t.Fatalf("%s: exit %d mode %q (%v)", item, code, r.Mode, err)
		}
		if !strings.Contains(e, "marcador de harness") {
			t.Errorf("%s: missing warning %q", item, e)
		}
	}
}
