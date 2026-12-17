package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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
	for _, args := range [][]string{{"--validar", "--gravar"}, {"--validar", "--sem-navegador"}, {"--respostas", "-", "--sem-navegador"}, {"--respostas"}} {
		if code, _, e := decidirCmd(t, t.TempDir(), "", args...); code != 1 || !strings.Contains(e, "uso:") {
			t.Errorf("%v: code=%d err=%q", args, code, e)
		}
	}
}

func TestDecidirGravarComRespostas(t *testing.T) {
	d := gitDir(t)
	raiz := filepath.Dir(d)
	for i := 0; i < 2; i++ {
		code, out, _ := decidirCmd(t, d, respostasOK, "--respostas", "-", "--gravar")
		if code != 0 {
			t.Fatalf("code=%d", code)
		}
		ns := decisoes(t, raiz)
		nome := time.Now().Format("2006-01-02") + "-banco.json" // a midnight crossing mid-test would flake; accepted
		if i == 1 {
			nome = strings.TrimSuffix(nome, ".json") + "-2.json"
		}
		if len(ns) != i+1 {
			t.Fatalf("arquivos = %v", ns)
		}
		if b, _ := os.ReadFile(filepath.Join(raiz, "docs", "decisoes", nome)); string(b) != out {
			t.Errorf("cópia difere do stdout:\n%s\n%s", b, out)
		}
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
