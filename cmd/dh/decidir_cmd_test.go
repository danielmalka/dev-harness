package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const decidirPerguntas = `{"versao":1,"tema":"Banco","itens":[
 {"id":"db","titulo":"Qual banco?","tipo":"escolha","obrigatoria":true,"opcoes":[{"id":"pg","rotulo":"Postgres"},{"id":"my","rotulo":"MySQL"}]},
 {"id":"plano","titulo":"Plano ok?","tipo":"ok_ajustar_rejeitar","obrigatoria":false}]}`

func runDecidirFiles(t *testing.T, files ...string) (code int, out, errOut string) {
	t.Helper()
	dir := t.TempDir()
	args := []string{"decidir", "--validar"}
	for i, content := range files {
		p := filepath.Join(dir, string(rune('a'+i))+".json")
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	var o, e strings.Builder
	code = run(args, strings.NewReader(""), &o, &e)
	return code, o.String(), e.String()
}

func TestDecidirValidarOK(t *testing.T) {
	resp := `{"versao":1,"tema":"Banco","respondido_em":"2026-12-16T10:00:00-03:00","itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}]}`
	for _, files := range [][]string{{decidirPerguntas}, {decidirPerguntas, resp}} {
		code, out, errOut := runDecidirFiles(t, files...)
		if code != 0 || out != "ok\n" || errOut != "" {
			t.Errorf("code=%d out=%q err=%q", code, out, errOut)
		}
	}
}

func TestDecidirValidarViolations(t *testing.T) {
	code, out, errOut := runDecidirFiles(t, `{"versao":2,"tema":"x","itens":[{"id":"a","titulo":"t","tipo":"escolha","obrigatoria":true}],"extra":1}`)
	if code != 1 || out != "" {
		t.Fatalf("code=%d out=%q", code, out)
	}
	for _, want := range []string{"versao: versão desconhecida", "extra: campo desconhecido", "itens[0].opcoes: campo obrigatório"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr lacks %q:\n%s", want, errOut)
		}
	}
}

func TestDecidirValidarRespostasViolation(t *testing.T) {
	resp := `{"versao":1,"tema":"Banco","respondido_em":"2026-12-16T10:00:00Z","itens":[{"id":"plano","decisao":"ajustar"}]}`
	code, _, errOut := runDecidirFiles(t, decidirPerguntas, resp)
	if code != 1 || !strings.Contains(errOut, "itens[0].texto") || !strings.Contains(errOut, `"db"`) {
		t.Errorf("code=%d err=%q", code, errOut)
	}
}

func TestDecidirUsageAndIO(t *testing.T) {
	for _, args := range [][]string{{"decidir"}, {"decidir", "a.json"}, {"decidir", "--validar"}, {"decidir", "--validar", "a", "b", "c"}, {"decidir", "--validar", "/nao/existe.json"}} {
		var o, e strings.Builder
		if code := run(args, strings.NewReader(""), &o, &e); code != 1 || o.String() != "" || e.String() == "" {
			t.Errorf("%v: code=%d out=%q err=%q", args, code, o.String(), e.String())
		}
	}
}

// An invalid questions file stops before the answers are read, and unreadable or malformed answers exit 1.
func TestDecidirValidarCasosDeBorda(t *testing.T) {
	validResp := `{"versao":1,"tema":"Banco","respondido_em":"2026-12-16T10:00:00Z","itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}]}`
	code, out, errOut := runDecidirFiles(t, `{"versao":2}`, validResp)
	if code != 1 || out != "" || !strings.Contains(errOut, "versao: versão desconhecida") || strings.Contains(errOut, "itens[0]") {
		t.Errorf("invalid perguntas: code=%d out=%q err=%q", code, out, errOut)
	}
	if code, out, errOut = runDecidirFiles(t, decidirPerguntas, `{`); code != 1 || out != "" || !strings.Contains(errOut, "JSON inválido") {
		t.Errorf("malformed respostas: code=%d out=%q err=%q", code, out, errOut)
	}
	p := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(p, []byte(decidirPerguntas), 0o644); err != nil {
		t.Fatal(err)
	}
	var o, e strings.Builder
	if code := run([]string{"decidir", "--validar", p, "/nao/existe.json"}, strings.NewReader(""), &o, &e); code != 1 || o.String() != "" || e.String() == "" {
		t.Errorf("missing respostas: code=%d out=%q err=%q", code, o.String(), e.String())
	}
	if code, _, errOut = runDecidirFiles(t, decidirPerguntas, `{"versao":1,"tema":"Banco","respondido_em":"2026-12-16T10:00:00Z","itens":[{"id":"db","decisao":"escolhida","opcao_id":"nao"},{"id":"x","decisao":"ok"}]}`); code != 1 ||
		!strings.Contains(errOut, "itens[0].opcao_id") || !strings.Contains(errOut, "itens[1].id: item inexistente") {
		t.Errorf("respostas violations: code=%d err=%q", code, errOut)
	}
}
