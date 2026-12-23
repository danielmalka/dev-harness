package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// exeSuffix is what LookPath needs to find a file on this system.
var exeSuffix = map[string]string{"windows": ".exe"}[runtime.GOOS]

type aberta struct {
	dir, nome string
	args      []string
}

// prepararAbrir puts fake binaries alone on PATH, moves to a folder with no harness and records what would run.
func prepararAbrir(t *testing.T, bins ...string) (bin, home, cwd string, calls *[]aberta) {
	t.Helper()
	bin, home = t.TempDir(), t.TempDir()
	for _, b := range bins {
		if err := os.WriteFile(filepath.Join(bin, b+exeSuffix), []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	t.Setenv("DH_HOME", home)
	t.Setenv("TMUX", "")
	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil { // go 1.22: no t.Chdir
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(before) })
	if cwd, err = os.Getwd(); err != nil {
		t.Fatal(err)
	}
	calls = new([]aberta)
	old := executarAbrir
	t.Cleanup(func() { executarAbrir = old })
	executarAbrir = func(dir, nome string, args []string, _ io.Reader, _, _ io.Writer) (int, error) {
		*calls = append(*calls, aberta{dir, nome, args})
		return 0, nil
	}
	return bin, home, cwd, calls
}

func escreverPerfil(t *testing.T, home, nome, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(home, "perfis"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "perfis", nome+".md"), []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func rodarAbrir(args ...string) (int, string) {
	var errs bytes.Buffer
	code := run(append([]string{"abrir"}, args...), strings.NewReader(""), io.Discard, &errs)
	return code, errs.String()
}

func TestAbrirArgvPorCLI(t *testing.T) {
	flags := map[string][]string{"agy": {"-i"}, "claude": {}, "codex": {}, "mcode": {}, "opencode": {"--prompt"}}
	bin, _, cwd, calls := prepararAbrir(t, "agy", "claude", "codex", "mcode", "opencode")
	perfil, err := perfisDoKit.ReadFile("perfis/dev.md")
	if err != nil {
		t.Fatal(err)
	}
	base := strings.TrimRight(string(perfil), "\r\n")
	const instr = "'a' \"b\" $(id) `id`; | & > x\n--yolo #h;"
	for cli, flag := range flags {
		for _, c := range []struct {
			tmux, instr, prompt string
		}{
			{"", instr, base + "\n\n" + instr},
			{"", "", base},
			{"s", instr, base + "\n\n" + strings.TrimSuffix(instr, ";") + `\;`},
		} {
			t.Setenv("TMUX", c.tmux)
			*calls = nil
			args := []string{cli, "dev"}
			if c.instr != "" {
				args = append(args, c.instr)
			}
			code, errs := rodarAbrir(args...)
			want := aberta{cwd, filepath.Join(bin, cli+exeSuffix), append(append([]string{}, flag...), c.prompt)}
			if c.tmux != "" {
				want = aberta{cwd, "tmux", append([]string{"new-window", "-c", cwd, "--", want.nome}, want.args...)}
			}
			if code != 0 || len(*calls) != 1 || !reflect.DeepEqual((*calls)[0], want) {
				t.Errorf("%s tmux=%q: code %d %q, got %q, want %q", cli, c.tmux, code, errs, *calls, want)
			}
		}
	}
}

func TestAbrirPerfis(t *testing.T) {
	_, home, _, calls := prepararAbrir(t, "claude")
	prompt := func(args ...string) string {
		t.Helper()
		*calls = nil
		if code, errs := rodarAbrir(append([]string{"claude"}, args...)...); code != 0 || len(*calls) != 1 {
			t.Fatalf("%q: code %d %q", args, code, errs)
		}
		return (*calls)[0].args[0]
	}
	for nome, papel := range map[string]string{
		"coordenador": "coordenador", "pm": "analista de produto", "dev": "desenvolvedor",
		"verificador": "verificador", "tester": "testador de tela e API",
	} {
		if got := prompt(nome); !strings.HasPrefix(got, "# Papel: "+papel+"\n") {
			t.Errorf("%s: %q", nome, got)
		}
	}
	// The rule each kit profile carries, not its whole text.
	for nome, regras := range map[string][]string{
		"coordenador": {"assuma o papel do agente `coordinator`", "não precisar de vários terminais"},
		"dev":         {"Sem PRD nem Tasks (arquivo, cartão ou texto com aceite), não implemente", "toda documentação do projeto afetada"},
		"verificador": {"não leia o relato", "Confira a documentação"},
		"tester":      {"abre a tela e/ou chama as APIs", "boas práticas de HTTP/HTTPS"},
		"pm":          {"entrevista o dono e escreve o PRD ou as Tasks"},
	} {
		got := prompt(nome)
		for _, regra := range regras {
			if !strings.Contains(got, regra) {
				t.Errorf("%s: missing %q", nome, regra)
			}
		}
	}
	escreverPerfil(t, home, "dev", "meu dev\r\n")
	if got := prompt("dev"); got != "meu dev" {
		t.Errorf("override: %q", got)
	}
	escreverPerfil(t, home, "dev", "editado")
	if got := prompt("dev"); got != "editado" {
		t.Errorf("edited: %q", got)
	}
	escreverPerfil(t, home, "novo", "--dangerously-skip-permissions")
	if got := prompt("novo"); got != "\n--dangerously-skip-permissions" {
		t.Errorf("dash: %q", got)
	}
}

func TestAbrirRecusa(t *testing.T) {
	_, home, _, calls := prepararAbrir(t, "claude")
	escreverPerfil(t, home, "meu", "m")
	// What "../x" would read if the name were not validated.
	if err := os.WriteFile(filepath.Join(home, "x.md"), []byte("fora"), 0o600); err != nil {
		t.Fatal(err)
	}
	perfis := "coordenador, dev, meu, pm, tester, verificador"
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"grok", "dev"}, "agy, claude, codex, mcode, opencode"},
		{[]string{"claude", "nada"}, perfis},
		{[]string{"claude", "../x"}, perfis},
		{[]string{"claude", ""}, perfis},
		{[]string{"agy", "dev"}, "a CLI agy não está instalada"},
		{[]string{"claude"}, "uso:"},
		{[]string{"claude", "dev", "a", "b"}, "uso:"},
		{[]string{"claude", "dev", "--worktree"}, "uso:"},
		{[]string{"claude", "dev", "--worktree", "a", "--worktree", "b"}, "opção repetida: --worktree"},
		{[]string{"claude", "dev", "--worktree=a", "--worktree", "b"}, "opção repetida: --worktree"},
		{[]string{"claude", "dev", "--worktre", "a"}, "opção desconhecida: --worktre\nuso: dh abrir"},
		{[]string{"claude", "dev", "-x"}, "opção desconhecida: -x\n"},
		{[]string{"claude", "dev", "--model"}, "--model exige um valor"},
		{[]string{"claude", "dev", "--model="}, "--model exige um valor"},
		{[]string{"claude", "dev", "--model", "--worktree"}, "--model exige um valor"},
		{[]string{"claude", "dev", "--model", "a", "--model=b"}, "opção repetida: --model"},
	} {
		code, errs := rodarAbrir(c.args...)
		if code != 1 || !strings.Contains(errs, c.want) || len(*calls) != 0 {
			t.Errorf("%q: code %d, calls %q, stderr %q, want %q", c.args, code, *calls, errs, c.want)
		}
	}
}

func TestAbrirAjuda(t *testing.T) {
	_, _, _, calls := prepararAbrir(t, "claude")
	for _, args := range [][]string{{"--help"}, {"-h"}, {"claude", "dev", "--help"}, {"claude", "dev", "--worktre", "-h"}} {
		var out, errs bytes.Buffer
		code := run(append([]string{"abrir"}, args...), strings.NewReader(""), &out, &errs)
		if code != 0 || len(*calls) != 0 || !strings.HasPrefix(out.String(), "uso: dh abrir <cli> <perfil>") || errs.Len() != 0 {
			t.Errorf("%q: code %d, calls %q, stdout %q, stderr %q", args, code, *calls, out.String(), errs.String())
		}
	}
}

func TestAbrirModelo(t *testing.T) {
	bin, _, cwd, calls := prepararAbrir(t, "agy", "claude", "codex", "mcode", "opencode")
	for cli, flags := range map[string][]string{"agy": {"--model", "m;", "-i"}, "claude": {"--model", "m;"}, "codex": {"--model", "m;"}, "mcode": {"--model", "m;"}} {
		for _, args := range [][]string{{cli, "dev", "--model", "m;"}, {"--model=m;", cli, "dev"}} {
			for _, tmux := range []string{"", "s"} {
				t.Setenv("TMUX", tmux)
				*calls = nil
				if code, errs := rodarAbrir(args...); code != 0 || len(*calls) != 1 {
					t.Fatalf("%q: code %d %q", args, code, errs)
				}
				got := (*calls)[0]
				argv, want := got.args, flags
				if tmux != "" {
					want = append([]string{"new-window", "-c", cwd, "--", filepath.Join(bin, cli+exeSuffix)}, flags...)
					want[6] = `m\;`
				}
				if len(argv) != len(want)+1 || !reflect.DeepEqual(argv[:len(want)], want) {
					t.Errorf("%q tmux=%q: got %q, want %q + prompt", args, tmux, argv, want)
				}
			}
		}
	}
	*calls = nil
	if code, errs := rodarAbrir("opencode", "dev", "--model", "a/b"); code != 1 || len(*calls) != 0 || !strings.Contains(errs, "a CLI opencode não tem flag de modelo") {
		t.Errorf("opencode: code %d, calls %q, stderr %q", code, *calls, errs)
	}
}

// The .cmd/.bat refusal has no test: LookPath on Linux returns the bare CLI name, so the extension never appears.
func TestAbrirFalhas(t *testing.T) {
	_, home, _, calls := prepararAbrir(t, "claude")
	executarAbrir = func(string, string, []string, io.Reader, io.Writer, io.Writer) (int, error) {
		return 0, errors.New("boom")
	}
	if code, errs := rodarAbrir("claude", "dev"); code != 1 || !strings.Contains(errs, "não foi possível abrir claude: boom") {
		t.Errorf("launch: code %d, stderr %q", code, errs)
	}
	if err := os.MkdirAll(filepath.Join(home, "perfis", "dev.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	if code, errs := rodarAbrir("claude", "dev"); code != 1 || len(*calls) != 0 || !strings.Contains(errs, "não foi possível ler o perfil dev") {
		t.Errorf("profile: code %d, stderr %q", code, errs)
	}
}

func TestTerminalInterativoSemTTY(t *testing.T) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	for nome, stdin := range map[string]io.Reader{"devnull": null, "pipe": r, "reader": strings.NewReader("s\n")} {
		if terminalInterativo(stdin) {
			t.Errorf("%s treated as a terminal", nome)
		}
	}
}
