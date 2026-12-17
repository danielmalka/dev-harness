package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielmalka/dev-harness/internal/decidir"
)

type safeBuf struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *safeBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *safeBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

var urlRE = regexp.MustCompile(`http://127\.0\.0\.1:\d+/`)

type sessao struct {
	url    string
	out    *safeBuf
	errOut *safeBuf
	code   chan int
}

// start runs the whole command in a goroutine with a fake opener and returns once the URL is on stderr.
func start(t *testing.T, ctx context.Context, args ...string) *sessao {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "p.json")
	if err := os.WriteFile(p, []byte(decidirPerguntas), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &sessao{out: &safeBuf{}, errOut: &safeBuf{}, code: make(chan int, 1)}
	pf := decidirParse(t)
	go func() {
		if len(args) > 0 { // --espera path goes through run to cover the flag parsing
			s.code <- run(append([]string{"decidir", p}, args...), strings.NewReader(""), s.out, s.errOut)
			return
		}
		s.code <- servirDecidir(ctx, pf, 0, nil, false, s.out, s.errOut)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if u := urlRE.FindString(s.errOut.String()); u != "" {
			s.url = u
			return s
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("sem URL no stderr: %q", s.errOut.String())
	return nil
}

func decidirParse(t *testing.T) decidir.Perguntas {
	p, vs := decidir.ParsePerguntas([]byte(decidirPerguntas))
	if len(vs) > 0 {
		t.Fatal(vs)
	}
	return p
}

func wait(t *testing.T, s *sessao) int {
	t.Helper()
	select {
	case c := <-s.code:
		return c
	case <-time.After(5 * time.Second):
		t.Fatal("o comando não saiu")
		return -1
	}
}

// fakeOpener replaces abrirURL; the returned func reports the URLs opened so far, waiting a moment for n of them.
func fakeOpener(t *testing.T, err error) func(n int) []string {
	t.Helper()
	var mu sync.Mutex
	var opened []string
	old := abrirURL
	abrirURL = func(u string) error {
		mu.Lock()
		defer mu.Unlock()
		opened = append(opened, u)
		return err
	}
	t.Cleanup(func() { abrirURL = old })
	return func(n int) []string {
		for i := 0; i < 200; i++ {
			mu.Lock()
			got := append([]string(nil), opened...)
			mu.Unlock()
			if len(got) >= n {
				return got
			}
			time.Sleep(5 * time.Millisecond)
		}
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), opened...)
	}
}

func postJSON(t *testing.T, url, body string) int {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

const envio = `{"itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}]}`

func TestDecidirServeEnviaEImprimeSoOJSON(t *testing.T) {
	opened := fakeOpener(t, nil)
	s := start(t, context.Background())
	if got := opened(1); len(got) != 1 || got[0] != s.url {
		t.Errorf("abridor chamado com %v, URL %s", got, s.url)
	}
	if postJSON(t, s.url+"enviar", `{"itens":[]}`) != 422 {
		t.Error("envio inválido não deu 422")
	}
	if postJSON(t, s.url+"enviar", envio) != 200 {
		t.Fatal("envio válido não deu 200")
	}
	if c := wait(t, s); c != 0 {
		t.Fatalf("código = %d", c)
	}
	one := decidir.ValidarRespostas(decidirParse(t), []byte(s.out.String()))
	if len(one) > 0 || !strings.HasPrefix(s.out.String(), "{\n  \"versao\": 1,") || strings.Count(s.out.String(), `"versao"`) != 1 || !strings.HasSuffix(s.out.String(), "}\n") {
		t.Errorf("stdout não é só o respostas.json: %q (%v)", s.out.String(), one)
	}
	if !strings.Contains(s.errOut.String(), s.url) {
		t.Errorf("stderr sem a URL: %q", s.errOut.String())
	}
}

func TestDecidirServeEscutaSoEmLoopback(t *testing.T) {
	fakeOpener(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	s := start(t, ctx)
	if !strings.HasPrefix(s.url, "http://127.0.0.1:") {
		t.Errorf("URL = %s", s.url)
	}
	cancel()
	wait(t, s)
}

func TestDecidirServeFalhaDoAbridorNaoFalha(t *testing.T) {
	fakeOpener(t, errors.New("sem xdg-open"))
	s := start(t, context.Background())
	if !strings.Contains(s.errOut.String(), "não consegui abrir o navegador") || !strings.Contains(s.errOut.String(), s.url) {
		t.Errorf("stderr = %q", s.errOut.String())
	}
	postJSON(t, s.url+"enviar", envio)
	if c := wait(t, s); c != 0 {
		t.Errorf("código = %d", c)
	}
}

func TestDecidirServeCancelarSai2SemImprimir(t *testing.T) {
	fakeOpener(t, nil)
	s := start(t, context.Background())
	if postJSON(t, s.url+"cancelar", "") != 200 {
		t.Fatal("cancelar")
	}
	if c := wait(t, s); c != 2 || s.out.String() != "" {
		t.Errorf("código=%d stdout=%q", c, s.out.String())
	}
}

func TestDecidirServeCtrlCSai2(t *testing.T) {
	fakeOpener(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	s := start(t, ctx)
	// An open /eventos stream must not keep the command alive after the interrupt.
	resp, err := http.Get(s.url + "eventos")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	t0 := time.Now()
	cancel()
	if c := wait(t, s); c != 2 || s.out.String() != "" {
		t.Errorf("código=%d stdout=%q", c, s.out.String())
	}
	if d := time.Since(t0); d > time.Second {
		t.Errorf("saiu em %v: o Shutdown esperou o fluxo /eventos", d)
	}
	if _, err := http.Get(s.url); err == nil {
		t.Error("o servidor continuou de pé")
	}
}

func TestDecidirServeEsperaEsgotadaSai3(t *testing.T) {
	fakeOpener(t, nil)
	s := start(t, context.Background(), "--espera", "300ms")
	if c := wait(t, s); c != 3 || s.out.String() != "" {
		t.Errorf("código=%d stdout=%q", c, s.out.String())
	}
}

func TestDecidirServeSemEsperaNaoExpira(t *testing.T) {
	fakeOpener(t, nil)
	s := start(t, context.Background())
	select {
	case c := <-s.code:
		t.Fatalf("saiu sozinho com código %d", c)
	case <-time.After(400 * time.Millisecond):
	}
	postJSON(t, s.url+"cancelar", "")
	wait(t, s)
}

func TestDecidirServeAbaFechadaSai2(t *testing.T) {
	fakeOpener(t, nil)
	s := start(t, context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", s.url+"eventos", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	t0 := time.Now()
	cancel()
	if c := wait(t, s); c != 2 || s.out.String() != "" {
		t.Errorf("código=%d stdout=%q", c, s.out.String())
	}
	if d := time.Since(t0); d > 10*time.Second {
		t.Errorf("demorou %v", d)
	}
}

func TestDecidirFlagsInvalidas(t *testing.T) {
	p := filepath.Join(t.TempDir(), "p.json")
	os.WriteFile(p, []byte(decidirPerguntas), 0o644)
	for _, args := range [][]string{
		{"decidir", p, "--espera"}, {"decidir", p, "--espera", "abc"}, {"decidir", p, "--espera", "-1s"}, {"decidir", p, "--espera", "0s"},
		{"decidir", p, "outro.json"}, {"decidir", p, "--nope"}, {"decidir", "--validar", p, "--espera", "1s"}, {"decidir", "--espera", "1s"},
	} {
		var o, e strings.Builder
		if c := run(args, strings.NewReader(""), &o, &e); c != 1 || o.String() != "" || e.String() == "" {
			t.Errorf("%v: code=%d out=%q err=%q", args, c, o.String(), e.String())
		}
	}
	// Invalid questions never start a server.
	bad := filepath.Join(t.TempDir(), "b.json")
	os.WriteFile(bad, []byte(`{"versao":2}`), 0o644)
	opened := fakeOpener(t, nil)
	var o, e strings.Builder
	if c := run([]string{"decidir", bad}, strings.NewReader(""), &o, &e); c != 1 || len(opened(0)) != 0 || !strings.Contains(e.String(), "versao") {
		t.Errorf("code=%d err=%q", c, e.String())
	}
}

func TestComandoAbrir(t *testing.T) {
	cases := map[string][]string{
		"linux":   {"xdg-open", "http://127.0.0.1:1/"},
		"darwin":  {"open", "http://127.0.0.1:1/"},
		"windows": {"rundll32", "url.dll,FileProtocolHandler", "http://127.0.0.1:1/"},
		"freebsd": {"xdg-open", "http://127.0.0.1:1/"},
	}
	for goos, want := range cases {
		n, a := comandoAbrir(goos, "http://127.0.0.1:1/")
		if got := append([]string{n}, a...); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: %v, want %v", goos, got, want)
		}
	}
}

// An accepted send wins over an interrupt that is ready at the same moment: the browser already got its 200.
func TestDecidirServeEnvioAceitoVenceCtrlCSimultaneo(t *testing.T) {
	old := abrirURL
	t.Cleanup(func() { abrirURL = old })
	for i := 0; i < 30; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		abrirURL = func(u string) error {
			if postJSON(t, u+"enviar", envio) != 200 {
				t.Error("envio recusado")
			}
			return nil
		}
		var o, e safeBuf
		code := servirComServidor(ctx, decidir.NovoServidor(decidirParse(t), time.Now), 0, nil, false, &o, &e)
		if code != 0 || !strings.HasPrefix(o.String(), "{") {
			t.Fatalf("rodada %d: código=%d stdout=%q", i, code, o.String())
		}
	}
}

// R35: a send inside --espera exits 0 with the JSON on stdout, not 3.
func TestDecidirServeEnvioDentroDaEsperaSai0(t *testing.T) {
	fakeOpener(t, nil)
	s := start(t, context.Background(), "--espera", "30s")
	if postJSON(t, s.url+"enviar", envio) != 200 {
		t.Fatal("envio válido não deu 200")
	}
	if c := wait(t, s); c != 0 || !strings.HasPrefix(s.out.String(), "{\n  \"versao\": 1,") {
		t.Errorf("código=%d stdout=%q", c, s.out.String())
	}
}

// The interrupt arrives while the POST handler is in the middle of the send (the clock, called under the send's lock, holds it):
// the send was accepted before the session closed, so the answers are printed and the exit is 0.
func TestDecidirServeCtrlCNoMeioDoEnvioNaoPerdeAsRespostas(t *testing.T) {
	dentro, solta := make(chan struct{}), make(chan struct{})
	var once sync.Once
	agora := func() time.Time {
		once.Do(func() { close(dentro) })
		<-solta
		return time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	}
	old := abrirURL
	t.Cleanup(func() { abrirURL = old })
	status := make(chan int, 1)
	abrirURL = func(u string) error {
		go func() {
			resp, err := http.Post(u+"enviar", "application/json", strings.NewReader(envio))
			if err != nil {
				status <- -1
				return
			}
			resp.Body.Close()
			status <- resp.StatusCode
		}()
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-dentro
		cancel()
		time.Sleep(100 * time.Millisecond) // let the command reach Encerrar and wait for the lock
		close(solta)
	}()
	var o, e safeBuf
	code := servirComServidor(ctx, decidir.NovoServidor(decidirParse(t), agora), 0, nil, false, &o, &e)
	if code != 0 || !strings.HasPrefix(o.String(), "{") {
		t.Errorf("código=%d stdout=%q stderr=%q", code, o.String(), e.String())
	}
	if st := <-status; st != 200 {
		t.Errorf("o navegador recebeu %d", st)
	}
}

type escritaQuebrada struct{}

func (escritaQuebrada) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }

func TestDecidirServeErroDeEscritaNoStdoutSai1(t *testing.T) {
	fakeOpener(t, nil)
	var e safeBuf
	done := make(chan int, 1)
	go func() {
		done <- servirDecidir(context.Background(), decidirParse(t), 0, nil, false, escritaQuebrada{}, &e)
	}()
	var url string
	for i := 0; i < 400 && url == ""; i++ {
		url = urlRE.FindString(e.String())
		time.Sleep(5 * time.Millisecond)
	}
	postJSON(t, url+"enviar", envio)
	if c := <-done; c != 1 || !strings.Contains(e.String(), "disco cheio") {
		t.Errorf("código=%d stderr=%q", c, e.String())
	}
}
