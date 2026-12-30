package doctor

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func mk(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// report runs the harness section for repo with an isolated home and returns the home too.
func report(t *testing.T, repo, home, settings string) string {
	t.Helper()
	t.Setenv("DH_HOME", home)
	var b bytes.Buffer
	printHarnessFor(&b, repo, home, settings)
	return b.String()
}

func TestHarnessRepoRegistered(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
	mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(repo)+": p\n")
	out := report(t, repo, home, filepath.Join(t.TempDir(), "none.json"))
	for _, want := range []string{"home: " + home, "mode: repo", "dir: " + filepath.Join(repo, ".harness"), "project.yaml: presente", "MEMORY.md: ausente"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, bad := range []string{"não está registrado", "existem os dois", "não está ignorado pelo git"} {
		if strings.Contains(out, bad) {
			t.Errorf("unexpected %q in:\n%s", bad, out)
		}
	}
}

func TestHarnessUnregisteredAndBoth(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
	out := report(t, repo, home, "")
	if !strings.Contains(out, "aviso: "+repo+" não está registrado em "+filepath.Join(home, "config.yaml")+": não aparece em dh projects até o dh link") {
		t.Errorf("no unregistered warning:\n%s", out)
	}
	mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(repo)+": p\n")
	os.MkdirAll(filepath.Join(home, "projects", "p"), 0o755)
	out = report(t, repo, home, "")
	if !strings.Contains(out, "mode: repo") || !strings.Contains(out, "aviso: "+filepath.Join(repo, ".harness")+" e "+filepath.Join(home, "projects", "p")+" existem os dois: vale o interno") {
		t.Errorf("no both warning:\n%s", out)
	}
}

func TestHarnessGlobalAndNone(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(repo)+": p\n")
	mk(t, filepath.Join(home, "projects", "p", "project.yaml"), "x\n")
	out := report(t, repo, home, "")
	if !strings.Contains(out, "mode: global") || !strings.Contains(out, "dir: "+filepath.Join(home, "projects", "p")) || strings.Contains(out, "aviso") {
		t.Errorf("global:\n%s", out)
	}
	moved := t.TempDir() // R6: repo moved, old path stays in the map
	out = report(t, moved, home, "")
	if !strings.Contains(out, "mode: none") || strings.Contains(out, "dir:") || !strings.Contains(out, "dica: não há harness para este diretório: rode /dh:setup (ou dh link)") {
		t.Errorf("none:\n%s", out)
	}
}

func TestHarnessLocalYamlIgnore(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	repo, home := t.TempDir(), t.TempDir()
	if err := exec.Command("git", "-C", repo, "init", "-q").Run(); err != nil {
		t.Skip("git init failed")
	}
	mk(t, filepath.Join(repo, ".harness", "local.yaml"), "x\n")
	mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(repo)+": p\n")
	const warn = "aviso: .harness/local.yaml não está ignorado pelo git"
	if out := report(t, repo, home, ""); !strings.Contains(out, warn) {
		t.Errorf("want warning:\n%s", out)
	}
	mk(t, filepath.Join(repo, ".gitignore"), ".harness/local.yaml\n")
	if out := report(t, repo, home, ""); strings.Contains(out, warn) {
		t.Errorf("unexpected warning:\n%s", out)
	}
	mk(t, filepath.Join(repo, ".gitignore"), ".harness/\n") // whole folder ignored: no warning either
	if out := report(t, repo, home, ""); strings.Contains(out, warn) || strings.Contains(out, "ignorado pelo git") {
		t.Errorf("unexpected warning:\n%s", out)
	}
}

func TestHarnessSettingsHint(t *testing.T) {
	repo, home, cfgDir := t.TempDir(), t.TempDir(), t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
	const hint = "dica: ~/.claude/settings.json não tem entrada em permissions.additionalDirectories que cubra " // + home
	settings := filepath.Join(cfgDir, "settings.json")
	if out := report(t, repo, home, settings); !strings.Contains(out, hint+home+`; acrescente `+strconv.Quote(home)+` (o dh nunca escreve esse arquivo)`) {
		t.Errorf("missing file: want hint:\n%s", out)
	}
	mk(t, settings, `{"permissions":{"additionalDirectories":["/elsewhere"]}}`)
	if out := report(t, repo, home, settings); !strings.Contains(out, hint) {
		t.Errorf("no entry: want hint:\n%s", out)
	}
	mk(t, settings, `{not json`)
	if out := report(t, repo, home, settings); !strings.Contains(out, "não pôde ser lido") {
		t.Errorf("bad json: want parse hint:\n%s", out)
	}
	mk(t, settings, `{"permissions":{"additionalDirectories":[`+strconv.Quote(home)+`]}}`)
	if out := report(t, repo, home, settings); strings.Contains(out, "dica:") {
		t.Errorf("covered: unexpected hint:\n%s", out)
	}
	// home inside the repository: never a hint
	inside := filepath.Join(repo, "dh-home")
	os.MkdirAll(inside, 0o755)
	if out := report(t, repo, inside, filepath.Join(cfgDir, "absent.json")); strings.Contains(out, "settings.json") {
		t.Errorf("home inside repo: unexpected hint:\n%s", out)
	}
	// "~/..." entries expand against the user home
	uh := t.TempDir()
	t.Setenv("HOME", uh)
	t.Setenv("USERPROFILE", uh)
	mk(t, settings, `{"permissions":{"additionalDirectories":["~/.harness"]}}`)
	if out := report(t, repo, filepath.Join(uh, ".harness"), settings); strings.Contains(out, "dica:") {
		t.Errorf("tilde entry: unexpected hint:\n%s", out)
	}
}

func TestHarnessUnknownHome(t *testing.T) {
	repo := t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
	t.Setenv("DH_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	var b bytes.Buffer
	printHarnessFor(&b, repo, "", "")
	if out := b.String(); !strings.Contains(out, "home: desconhecido") || !strings.Contains(out, "defina DH_HOME") {
		t.Errorf("unknown home:\n%s", out)
	}
}

func TestSettingsHintSuggestsCustomHome(t *testing.T) {
	uh, custom := t.TempDir(), t.TempDir()
	t.Setenv("HOME", uh)
	t.Setenv("USERPROFILE", uh)
	if h := settingsHint(filepath.Join(uh, "none.json"), custom); !strings.Contains(h, "acrescente "+strconv.Quote(custom)) {
		t.Errorf("custom home: %s", h)
	}
	if h := settingsHint(filepath.Join(uh, "none.json"), filepath.Join(uh, ".harness")); !strings.Contains(h, `acrescente "~/.harness"`) {
		t.Errorf("default home: %s", h)
	}
}

func TestHarnessPdocsOnlyNoBothWarning(t *testing.T) {
	combos := map[string][]string{
		"pdocs":             {"pdocs/"},
		"mocks":             {"mocks/"},
		"local.yaml":        {"local.yaml"},
		"pdocs+mocks":       {"pdocs/", "mocks/"},
		"pdocs+local.yaml":  {"pdocs/", "local.yaml"},
		"mocks+local.yaml":  {"mocks/", "local.yaml"},
		"pdocs+mocks+local": {"pdocs/", "mocks/", "local.yaml"},
	}
	for name, items := range combos {
		repo, home := t.TempDir(), t.TempDir()
		mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
		mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(repo)+": p\n")
		g := filepath.Join(home, "projects", "p")
		for _, it := range items {
			if strings.HasSuffix(it, "/") {
				os.MkdirAll(filepath.Join(g, it), 0o755)
			} else {
				mk(t, filepath.Join(g, it), "x\n")
			}
		}
		if out := report(t, repo, home, ""); strings.Contains(out, "existem os dois") {
			t.Errorf("%s: unexpected both warning:\n%s", name, out)
		}
		mk(t, filepath.Join(g, "project.yaml"), "x\n")
		if out := report(t, repo, home, ""); !strings.Contains(out, "existem os dois") {
			t.Errorf("%s: no both warning:\n%s", name, out)
		}
	}
}

func TestHarnessSymlinkedCwd(t *testing.T) {
	real, home := t.TempDir(), t.TempDir()
	real, _ = filepath.EvalSymlinks(real)
	link := filepath.Join(t.TempDir(), "ln")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks unavailable")
	}
	mk(t, filepath.Join(real, ".harness", "project.yaml"), "x\n")
	mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(real)+": p\n")
	os.MkdirAll(filepath.Join(home, "projects", "p"), 0o755)
	out := report(t, link, home, "")
	if strings.Contains(out, "não está registrado") || !strings.Contains(out, "existem os dois") {
		t.Errorf("symlinked cwd:\n%s", out)
	}
}

func TestHarnessMemorySize(t *testing.T) {
	for _, tc := range []struct {
		n    int
		warn bool
	}{{39999, false}, {40000, false}, {40001, true}} {
		repo, home := t.TempDir(), t.TempDir()
		mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
		mk(t, filepath.Join(repo, ".harness", "MEMORY.md"), strings.Repeat("a", tc.n))
		out := report(t, repo, home, "")
		size := fmt.Sprintf("tamanho do MEMORY.md: %d bytes", tc.n)
		warn := fmt.Sprintf("aviso: o MEMORY.md tem %d bytes, acima do orçamento de 40000: rode /dh:consolidate-memory", tc.n)
		if !strings.Contains(out, size) || !strings.Contains(out, "MEMORY.md: presente") {
			t.Errorf("%d: missing size line in:\n%s", tc.n, out)
		}
		if strings.Contains(out, warn) != tc.warn {
			t.Errorf("%d: warning=%v want %v in:\n%s", tc.n, !tc.warn, tc.warn, out)
		}
	}
	repo, home := t.TempDir(), t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
	if out := report(t, repo, home, ""); strings.Contains(out, "tamanho do MEMORY.md") {
		t.Errorf("size line without MEMORY.md:\n%s", out)
	}
}

// PRD-035 R5: the doctor lists FACTS.md only when it exists, prints its size and warns past 150 lines or 12 KB, as it does for the 40000 bytes of MEMORY.md.
func TestHarnessFactsSize(t *testing.T) {
	lines := func(n int) string { return strings.Repeat("l\n", n) }
	for _, tc := range []struct {
		name         string
		content      string
		warnLines    bool
		warnBytes    bool
		sizeLineWant string
	}{
		{"150 lines", lines(150), false, false, "tamanho do FACTS.md: 150 linhas, 300 bytes"},
		{"151 lines", lines(151), true, false, "tamanho do FACTS.md: 151 linhas, 302 bytes"},
		{"12288 bytes", strings.Repeat("a", 12288), false, false, "tamanho do FACTS.md: 1 linhas, 12288 bytes"},
		{"12289 bytes", strings.Repeat("a", 12289), false, true, "tamanho do FACTS.md: 1 linhas, 12289 bytes"},
		{"both", lines(200) + strings.Repeat("a", 12300), true, true, ""},
	} {
		repo, home := t.TempDir(), t.TempDir()
		mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
		mk(t, filepath.Join(repo, ".harness", "FACTS.md"), tc.content)
		out := report(t, repo, home, "")
		if !strings.Contains(out, "FACTS.md: presente") {
			t.Errorf("%s: no presence line in:\n%s", tc.name, out)
		}
		if tc.sizeLineWant != "" && !strings.Contains(out, tc.sizeLineWant) {
			t.Errorf("%s: want %q in:\n%s", tc.name, tc.sizeLineWant, out)
		}
		if got := strings.Contains(out, "acima do teto de 150: peça ao Coordenador a curadoria"); got != tc.warnLines {
			t.Errorf("%s: lines warning=%v want %v in:\n%s", tc.name, got, tc.warnLines, out)
		}
		if got := strings.Contains(out, "acima do teto de 12288 (12 KB): peça ao Coordenador a curadoria"); got != tc.warnBytes {
			t.Errorf("%s: bytes warning=%v want %v in:\n%s", tc.name, got, tc.warnBytes, out)
		}
	}
	repo, home := t.TempDir(), t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "x\n")
	if out := report(t, repo, home, ""); strings.Contains(out, "FACTS.md") {
		t.Errorf("FACTS.md mentioned without the file:\n%s", out)
	}
}

// ADR-011: the `language` option no longer exists. A legacy line in project.yaml or config.yaml is read, ignored, NEVER rewritten, and the doctor only warns (no failure).
func TestLegacyLanguageWarnsWithoutFailingAndNeverRewritesTheFiles(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	project := "language: en\nprofile: none\n"
	cfg := "language: en\nprojects:\n  " + strconv.Quote(repo) + ": p\n"
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), project)
	mk(t, filepath.Join(home, "config.yaml"), cfg)
	var b bytes.Buffer
	t.Setenv("DH_HOME", home)
	printHarnessFor(&b, repo, home, "")
	out := b.String()
	for _, file := range []string{filepath.Join(repo, ".harness", "project.yaml"), filepath.Join(home, "config.yaml")} {
		want := "aviso: `language` não existe mais e é ignorada (o kit é só pt-BR); pode apagar a linha de " + file
		if !strings.Contains(out, want) {
			t.Errorf("falta o aviso de %s:\n%s", file, out)
		}
	}
	for path, want := range map[string]string{filepath.Join(repo, ".harness", "project.yaml"): project, filepath.Join(home, "config.yaml"): cfg} {
		if got, _ := os.ReadFile(path); string(got) != want {
			t.Errorf("%s foi reescrito: %q", path, got)
		}
	}
}

func TestNoLegacyLanguageNoWarning(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	mk(t, filepath.Join(repo, ".harness", "project.yaml"), "profile: none\nconventions:\n  other: 1\n")
	mk(t, filepath.Join(home, "config.yaml"), "mode: repo\nprojects:\n  "+strconv.Quote(repo)+": p\n")
	out := report(t, repo, home, "")
	if strings.Contains(out, "language") || strings.Contains(out, "erro:") {
		t.Errorf("sem linha antiga não há aviso nem erro:\n%s", out)
	}
}

// conventions.code_language no longer exists (ADR-011, amendment of 2026-12-05): any value is read, ignored, never rewritten, and the doctor only warns.
func TestLegacyCodeLanguageWarnsWithoutFailingAndNeverRewritesTheFile(t *testing.T) {
	for _, value := range []string{"en", "pt-br", "xx"} {
		repo, home := t.TempDir(), t.TempDir()
		path := filepath.Join(repo, ".harness", "project.yaml")
		body := "conventions:\n  code_language: " + value + "\n"
		mk(t, path, body)
		mk(t, filepath.Join(home, "config.yaml"), "projects:\n  "+strconv.Quote(repo)+": p\n")
		t.Setenv("DH_HOME", home)
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chdir(repo); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chdir(cwd); err != nil {
				t.Errorf("chdir de volta para %s: %v", cwd, err)
			}
		})
		var b bytes.Buffer
		status := Run(t.TempDir(), &b)
		want := "aviso: `conventions.code_language` não existe mais e é ignorada (commits e comentários de código são sempre em inglês); pode apagar a linha de " + path
		if status != 0 || !strings.Contains(b.String(), want) || !strings.Contains(b.String(), "status: aprovado") || strings.Contains(b.String(), "erro:") {
			t.Errorf("%s: status %d\n%s", value, status, b.String())
		}
		if got, _ := os.ReadFile(path); string(got) != body {
			t.Errorf("%s foi reescrito: %q", path, got)
		}
	}
}

func TestHarnessAgentsSize(t *testing.T) {
	over := func(n int, what string) string {
		return fmt.Sprintf("aviso: a soma dos AGENTS.md passa de %d bytes (%s)", n, what)
	}
	for _, tc := range []struct {
		name      string
		root, sub int // -1: no file
		sum       int
		warn      string
		codex     bool
	}{
		{"none", -1, -1, 0, "", false},
		{"small", 24 * 1024, -1, 24 * 1024, "", false},
		{"review", 24*1024 + 1, -1, 24*1024 + 1, over(24576, "24 KB"), false},
		{"at codex limit", 32 * 1024, -1, 32 * 1024, over(24576, "24 KB"), false},
		{"codex", 32*1024 + 1, -1, 32*1024 + 1, over(32768, "32 KB"), true},
		{"sum", 20000, 20000, 40000, over(32768, "32 KB"), true},
		{"sub only", -1, 100, 100, "", false},
	} {
		for _, withGit := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s git=%v", tc.name, withGit), func(t *testing.T) {
				repo := t.TempDir()
				if withGit {
					if err := exec.Command("git", "init", "-q", repo).Run(); err != nil {
						t.Skip("no git:", err)
					}
					// ignored folders only exist for git
					mk(t, filepath.Join(repo, ".gitignore"), "ignored/\n")
					mk(t, filepath.Join(repo, "ignored", "AGENTS.md"), strings.Repeat("a", 90000))
				} else {
					t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(repo))
				}
				if tc.root >= 0 {
					mk(t, filepath.Join(repo, "AGENTS.md"), strings.Repeat("a", tc.root))
				}
				if tc.sub >= 0 {
					mk(t, filepath.Join(repo, "a", "AGENTS.md"), strings.Repeat("a", tc.sub))
				}
				// none of these may count: ignored, dependency and worktree folders, and links leaving the repository
				big := strings.Repeat("a", 90000)
				for _, d := range []string{".git/x", "node_modules/x", "vendor/x", ".worktrees/x"} {
					mk(t, filepath.Join(repo, d, "AGENTS.md"), big)
				}
				outside := t.TempDir()
				mk(t, filepath.Join(outside, "AGENTS.md"), big)
				if err := os.MkdirAll(filepath.Join(repo, "link"), 0o755); err != nil {
					t.Fatal(err)
				}
				_ = os.Symlink(filepath.Join(outside, "AGENTS.md"), filepath.Join(repo, "link", "AGENTS.md"))
				_ = os.Symlink(outside, filepath.Join(repo, "linkdir"))

				out := report(t, repo, t.TempDir(), "")
				if tc.root < 0 && tc.sub < 0 {
					if strings.Contains(out, "AGENTS.md") {
						t.Fatalf("line without AGENTS.md:\n%s", out)
					}
					return
				}
				if want := fmt.Sprintf("maior soma dos AGENTS.md num caminho: %d bytes", tc.sum); !strings.Contains(out, want) {
					t.Fatalf("missing %q:\n%s", want, out)
				}
				if got := strings.Contains(out, fmt.Sprintf("tamanho do AGENTS.md: %d bytes", tc.root)); got != (tc.root >= 0) {
					t.Errorf("root size line = %v:\n%s", got, out)
				}
				if tc.warn == "" && strings.Contains(out, "aviso: a soma") || !strings.Contains(out, tc.warn) {
					t.Errorf("warning, want %q:\n%s", tc.warn, out)
				}
				if strings.Contains(out, "o Codex corta") != tc.codex {
					t.Errorf("codex text, want %v:\n%s", tc.codex, out)
				}
			})
		}
	}
}

// The AGENTS.md warning changes neither the status nor the exit code of the doctor, and nothing in the project is written.
func TestAgentsSizeWarningOnlyWarns(t *testing.T) {
	repo := t.TempDir()
	path := filepath.Join(repo, "AGENTS.md")
	content := strings.Repeat("a", 40000)
	mk(t, path, content)
	t.Setenv("DH_HOME", t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(repo))
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	var out bytes.Buffer
	status := Run(repo, &out)
	if status != 0 || !strings.Contains(out.String(), "aviso: a soma dos AGENTS.md") || !strings.HasSuffix(out.String(), "status: aprovado\n") {
		t.Fatalf("status %d:\n%s", status, out.String())
	}
	entries, err := os.ReadDir(repo)
	if err != nil || len(entries) != 1 {
		t.Fatalf("project changed: %v %v", entries, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != content {
		t.Fatalf("AGENTS.md changed: %v", err)
	}
}
