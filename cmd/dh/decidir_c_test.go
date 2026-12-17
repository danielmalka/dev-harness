package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const respostasOK = `{"versao":1,"tema":"Banco","respondido_em":"2026-12-16T10:00:00-03:00","itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}]}`

// decidirCmd runs `dh decidir` in dir with the questions in a file and returns the exit code and both streams.
func decidirCmd(t *testing.T, dir, stdin string, args ...string) (int, string, string) {
	t.Helper()
	chdir(t, dir)
	p := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(p, []byte(decidirPerguntas), 0o644); err != nil {
		t.Fatal(err)
	}
	var o, e strings.Builder
	code := run(append([]string{"decidir", p}, args...), strings.NewReader(stdin), &o, &e)
	return code, o.String(), e.String()
}

func gitDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if out, err := exec.Command("git", "-C", d, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git indisponível: %v %s", err, out)
	}
	sub := filepath.Join(d, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	return sub
}

func decisoes(t *testing.T, raiz string) []string {
	t.Helper()
	es, _ := os.ReadDir(filepath.Join(raiz, "docs", "decisoes"))
	var n []string
	for _, e := range es {
		n = append(n, e.Name())
	}
	return n
}

func TestDecidirRespostasArquivoEStdin(t *testing.T) {
	f := filepath.Join(t.TempDir(), "r.json")
	os.WriteFile(f, []byte(respostasOK), 0o644)
	c1, o1, e1 := decidirCmd(t, t.TempDir(), "", "--respostas", f)
	c2, o2, _ := decidirCmd(t, t.TempDir(), respostasOK, "--respostas", "-")
	if c1 != 0 || c2 != 0 || o1 != o2 || e1 != "" || !strings.HasPrefix(o1, "{\n  \"versao\": 1,") || !strings.HasSuffix(o1, "}\n") {
		t.Errorf("codes %d/%d err=%q\n%s\n%s", c1, c2, e1, o1, o2)
	}
}

func TestDecidirRespostasInvalida(t *testing.T) {
	code, out, errOut := decidirCmd(t, t.TempDir(), `{"versao":1,"tema":"Banco","respondido_em":"2026-12-16T10:00:00Z","itens":[]}`, "--respostas", "-")
	if code != 1 || out != "" || !strings.Contains(errOut, `"db"`) {
		t.Errorf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestDecidirFlagsConflitantes(t *testing.T) {
	for _, args := range [][]string{{"--validar", "--gravar"}, {"--validar", "--sem-navegador"}, {"--respostas", "-", "--sem-navegador"}, {"--respostas"},
		{"--validar", "--respostas", "-"}, {"--respostas", "-", "--espera", "1s"}} {
		if code, _, e := decidirCmd(t, t.TempDir(), "", args...); code != 1 || !strings.Contains(e, "uso:") {
			t.Errorf("%v: code=%d err=%q", args, code, e)
		}
	}
}

func TestDecidirGravarComRespostas(t *testing.T) {
	d := gitDir(t)
	raiz := filepath.Dir(d)
	// The date is read before and after the runs so a midnight crossing cannot flake the test.
	antes := time.Now().Format("2006-01-02")
	nome := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-banco(-2)?\.json$`)
	var saidas []string
	for i := 0; i < 2; i++ {
		code, out, _ := decidirCmd(t, d, respostasOK, "--respostas", "-", "--gravar")
		if code != 0 {
			t.Fatalf("code=%d", code)
		}
		saidas = append(saidas, out)
	}
	depois := time.Now().Format("2006-01-02")
	ns := decisoes(t, raiz)
	if len(ns) != 2 {
		t.Fatalf("arquivos = %v", ns)
	}
	for _, n := range ns {
		m := nome.FindStringSubmatch(n)
		if m == nil || (m[1] != antes && m[1] != depois) {
			t.Errorf("nome inesperado: %s (datas %s..%s)", n, antes, depois)
		}
		if b, _ := os.ReadFile(filepath.Join(raiz, "docs", "decisoes", n)); string(b) != saidas[0] {
			t.Errorf("%s: cópia difere do stdout:\n%s\n%s", n, b, saidas[0])
		}
	}
	if antes == depois && !(ns[0] == antes+"-banco-2.json" && ns[1] == antes+"-banco.json") && !(ns[1] == antes+"-banco-2.json" && ns[0] == antes+"-banco.json") {
		t.Errorf("sem o sufixo -2 no mesmo dia: %v", ns)
	}
	if _, err := os.Stat(filepath.Join(d, "docs")); err == nil {
		t.Error("gravou na pasta atual em vez da raiz do repositório")
	}
}

func TestDecidirSemGravarNaoCriaNada(t *testing.T) {
	d := gitDir(t)
	decidirCmd(t, d, respostasOK, "--respostas", "-")
	if _, err := os.Stat(filepath.Join(filepath.Dir(d), "docs")); err == nil {
		t.Error("docs/ criada sem --gravar")
	}
}

func TestDecidirGravarForaDeGitFalhaAntesDeTudo(t *testing.T) {
	opened := fakeOpener(t, nil)
	dir := t.TempDir()
	for _, args := range [][]string{{"--gravar"}, {"--gravar", "--respostas", filepath.Join(dir, "nao-existe.json")}} {
		code, out, errOut := decidirCmd(t, dir, "", args...)
		if code != 1 || out != "" || !strings.Contains(errOut, "--gravar pede um repositório git") || strings.Contains(errOut, "http://") {
			t.Errorf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
	if len(opened(1)) != 0 {
		t.Error("o servidor subiu")
	}
}

func TestDecidirSemNavegadorENaoChamaOAbridor(t *testing.T) {
	opened := fakeOpener(t, nil)
	d := gitDir(t)
	chdir(t, d)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := start(t, ctx, "--sem-navegador", "--gravar")
	if postJSON(t, s.url+"enviar", envio) != 200 {
		t.Fatal("envio válido não deu 200")
	}
	if c := wait(t, s); c != 0 {
		t.Fatalf("código = %d", c)
	}
	if got := opened(1); len(got) != 0 {
		t.Errorf("abridor chamado: %v", got)
	}
	ns := decisoes(t, filepath.Dir(d))
	if len(ns) != 1 {
		t.Fatalf("arquivos = %v", ns)
	}
	if b, _ := os.ReadFile(filepath.Join(filepath.Dir(d), "docs", "decisoes", ns[0])); string(b) != s.out.String() {
		t.Errorf("cópia difere do stdout")
	}
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

// Nothing in `dh decidir` takes a host: any such flag is a usage error (PRD-038 R27).
func TestDecidirNenhumaFlagAceitaHost(t *testing.T) {
	for _, args := range [][]string{{"--host", "0.0.0.0"}, {"--bind", "0.0.0.0:80"}, {"--addr", ":8080"}, {"--listen", "0.0.0.0"}, {"--sem-navegador", "--host", "0.0.0.0"}} {
		if code, out, e := decidirCmd(t, t.TempDir(), "", args...); code != 1 || out != "" || !strings.Contains(e, "uso:") {
			t.Errorf("%v: code=%d out=%q err=%q", args, code, out, e)
		}
	}
}

// --sem-navegador keeps the server on loopback and puts the URL on stderr, without calling the opener (R27).
func TestDecidirSemNavegadorUrlNoStderr(t *testing.T) {
	opened := fakeOpener(t, nil)
	s := start(t, context.Background(), "--sem-navegador")
	if !strings.HasPrefix(s.url, "http://127.0.0.1:") || !strings.Contains(s.errOut.String(), "formulário em "+s.url) {
		t.Errorf("url=%q stderr=%q", s.url, s.errOut.String())
	}
	if postJSON(t, s.url+"enviar", envio) != 200 {
		t.Fatal("o servidor não seguiu de pé")
	}
	if c := wait(t, s); c != 0 || len(opened(1)) != 0 {
		t.Errorf("código=%d abridor=%v", c, opened(0))
	}
}

// --respostas never starts a server or opens a browser (R28).
func TestDecidirRespostasNaoSobeServidor(t *testing.T) {
	opened := fakeOpener(t, nil)
	code, _, errOut := decidirCmd(t, t.TempDir(), respostasOK, "--respostas", "-")
	if code != 0 || strings.Contains(errOut, "http://") || len(opened(1)) != 0 {
		t.Errorf("code=%d err=%q abridor=%v", code, errOut, opened(0))
	}
}

// --gravar writes only under docs/decisoes of the repository, never in the harness dir (R29).
func TestDecidirGravarNaoEscreveNoHarnessDir(t *testing.T) {
	home := os.Getenv("DH_HOME")
	antes, _ := os.ReadDir(home)
	d := gitDir(t)
	if code, _, e := decidirCmd(t, d, respostasOK, "--respostas", "-", "--gravar"); code != 0 {
		t.Fatalf("code=%d err=%q", code, e)
	}
	if depois, _ := os.ReadDir(home); len(depois) != len(antes) {
		t.Errorf("DH_HOME mudou: %d -> %d entradas", len(antes), len(depois))
	}
	if len(decisoes(t, filepath.Dir(d))) != 1 {
		t.Error("a cópia não foi para docs/decisoes")
	}
}

// A hostile tema is reduced to a slug: the copy always lands inside docs/decisoes (R15, R29).
func TestDecidirGravarTemaHostilNaoEscapa(t *testing.T) {
	for tema, slug := range map[string]string{"../x": "x", "a/b": "a-b", ".oculto": "oculto", "..\\..\\y": "y"} {
		d := gitDir(t)
		raiz := filepath.Dir(d)
		chdir(t, d)
		dir := t.TempDir()
		pf, rf := filepath.Join(dir, "p.json"), filepath.Join(dir, "r.json")
		os.WriteFile(pf, []byte(strings.Replace(decidirPerguntas, `"tema":"Banco"`, `"tema":`+strconv.Quote(tema), 1)), 0o644)
		os.WriteFile(rf, []byte(strings.Replace(respostasOK, `"tema":"Banco"`, `"tema":`+strconv.Quote(tema), 1)), 0o644)
		var o, e strings.Builder
		if code := run([]string{"decidir", pf, "--respostas", rf, "--gravar"}, strings.NewReader(""), &o, &e); code != 0 {
			t.Errorf("%q: code=%d err=%q", tema, code, e.String())
			continue
		}
		want := time.Now().Format("2006-01-02") + "-" + slug + ".json"
		if ns := decisoes(t, raiz); len(ns) != 1 || (ns[0] != want && !strings.HasSuffix(ns[0], "-"+slug+".json")) {
			t.Errorf("%q: arquivos = %v, quer %s", tema, ns, want)
		}
		if es, _ := os.ReadDir(raiz); len(es) != 3 { // .git, docs and the sub folder of gitDir only
			t.Errorf("%q: a raiz ganhou entradas além de docs: %v", tema, es)
		}
	}
}
