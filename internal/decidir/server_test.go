package decidir

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const perguntasJSON = `{"versao":1,"tema":"Banco","itens":[
 {"id":"db","titulo":"Qual <script>alert(1)</script> banco?","tipo":"escolha","obrigatoria":true,"opcoes":[{"id":"pg","rotulo":"Postgres"},{"id":"my","rotulo":"MySQL"}]},
 {"id":"plano","titulo":"Plano ok?","tipo":"ok_ajustar_rejeitar","obrigatoria":false},
 {"id":"nota","titulo":"Nota","tipo":"texto","obrigatoria":false}]}`

var relogio = time.Date(2026, 12, 16, 10, 0, 0, 0, time.FixedZone("BRT", -3*3600))

func novo(t *testing.T) (*Servidor, *httptest.Server) {
	t.Helper()
	p, vs := ParsePerguntas([]byte(perguntasJSON))
	if len(vs) > 0 {
		t.Fatal(vs)
	}
	s := NovoServidor(p, func() time.Time { return relogio })
	s.DefinirCarencia(80 * time.Millisecond)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	if err := s.DefinirEndereco(ts.Listener.Addr().String()); err != nil {
		t.Fatal(err)
	}
	return s, ts
}

func post(t *testing.T, url, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func esperaResultado(t *testing.T, s *Servidor, d time.Duration) (Resposta, bool) {
	t.Helper()
	select {
	case r := <-s.Resultado():
		return r, true
	case <-time.After(d):
		return Resposta{}, false
	}
}

func abreEventos(t *testing.T, ts *httptest.Server) context.CancelFunc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/eventos", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content-type = %q", ct)
	}
	t.Cleanup(func() { cancel(); resp.Body.Close() })
	return cancel
}

const envioValido = `{"itens":[{"id":"nota","decisao":"texto","texto":"ok"},{"id":"db","decisao":"escolhida","opcao_id":"pg"}]}`

func TestEnviarValidoCompletaOrdenaEUmaVez(t *testing.T) {
	s, ts := novo(t)
	if code, body := post(t, ts.URL+"/enviar", envioValido); code != 200 || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("code=%d body=%s", code, body)
	}
	r, ok := esperaResultado(t, s, time.Second)
	if !ok || r.Cancelada {
		t.Fatalf("resultado = %+v ok=%v", r, ok)
	}
	var got struct {
		Versao       int
		Tema         string
		RespondidoEm string `json:"respondido_em"`
		Itens        []struct{ ID, Decisao string }
	}
	if err := json.Unmarshal(r.JSON, &got); err != nil {
		t.Fatal(err)
	}
	if got.Versao != 1 || got.Tema != "Banco" || got.RespondidoEm != "2026-12-16T10:00:00-03:00" {
		t.Errorf("cabeçalho = %+v", got)
	}
	want := []string{"db:escolhida", "plano:pulada", "nota:texto"}
	for i, it := range got.Itens {
		if i >= len(want) || it.ID+":"+it.Decisao != want[i] {
			t.Errorf("itens = %+v, want %v", got.Itens, want)
			break
		}
	}
	if !strings.Contains(string(r.JSON), "\n  ") {
		t.Errorf("JSON não está indentado: %s", r.JSON)
	}
	if vs := ValidarRespostas(s.p, r.JSON); len(vs) > 0 {
		t.Errorf("a saída não valida: %v", vs)
	}
	// R20: a second send gets 409 and produces no second result.
	if code, _ := post(t, ts.URL+"/enviar", envioValido); code != 409 {
		t.Errorf("segundo envio = %d, quero 409", code)
	}
	if _, ok := esperaResultado(t, s, 50*time.Millisecond); ok {
		t.Error("segundo resultado entregue")
	}
}

func TestEnviarInvalidoDevolve422EContinuaEsperando(t *testing.T) {
	s, ts := novo(t)
	for _, body := range []string{
		`{"itens":[{"id":"plano","decisao":"ok"}]}`,                // mandatory db missing
		`{"itens":[{"id":"db","decisao":"escolhida"},{"id":"x"}]}`, // missing option, unknown item
		`{"itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}],"extra":1}`,
		`{"x":1}`, `[]`, `nao json`, `{"itens":3}`,
	} {
		code, out := post(t, ts.URL+"/enviar", body)
		var v struct {
			Violacoes []struct{ Caminho, Mensagem string }
		}
		if code != 422 || json.Unmarshal([]byte(out), &v) != nil || len(v.Violacoes) == 0 || v.Violacoes[0].Caminho == "" || v.Violacoes[0].Mensagem == "" {
			t.Errorf("%s: code=%d out=%s", body, code, out)
		}
	}
	if _, ok := esperaResultado(t, s, 50*time.Millisecond); ok {
		t.Fatal("um envio inválido encerrou a sessão")
	}
	if code, _ := post(t, ts.URL+"/enviar", envioValido); code != 200 {
		t.Errorf("envio válido depois do inválido = %d", code)
	}
}

func TestCancelar(t *testing.T) {
	s, ts := novo(t)
	if code, _ := post(t, ts.URL+"/cancelar", ""); code != 200 {
		t.Fatalf("code=%d", code)
	}
	if r, ok := esperaResultado(t, s, time.Second); !ok || !r.Cancelada || r.JSON != nil {
		t.Errorf("resultado = %+v ok=%v", r, ok)
	}
	if code, _ := post(t, ts.URL+"/enviar", envioValido); code != 409 {
		t.Errorf("envio depois de cancelar = %d, quero 409", code)
	}
}

func TestHostEOrigemEstranhosSaoRecusados(t *testing.T) {
	_, ts := novo(t)
	porta := ts.Listener.Addr().String()[strings.LastIndexByte(ts.Listener.Addr().String(), ':'):]
	get := func(host, origin string) int {
		req, _ := http.NewRequest("GET", ts.URL+"/perguntas.json", nil)
		if host != "" {
			req.Host = host
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	for _, h := range []string{"127.0.0.1" + porta, "localhost" + porta, "LOCALHOST" + porta} {
		if c := get(h, ""); c != 200 {
			t.Errorf("Host %s = %d", h, c)
		}
	}
	for _, h := range []string{"evil.example" + porta, "127.0.0.1:1", "localhost", "127.0.0.1", "0.0.0.0" + porta, "evil.example"} {
		if c := get(h, ""); c != http.StatusMisdirectedRequest {
			t.Errorf("Host %s = %d, quero 421", h, c)
		}
	}
	if c := get("", "http://evil.example"); c != 403 {
		t.Errorf("Origin estranha = %d, quero 403", c)
	}
	if c := get("", ts.URL); c != 200 {
		t.Errorf("Origin própria = %d", c)
	}
}

func TestSemEnderecoTudoERecusado(t *testing.T) {
	p, _ := ParsePerguntas([]byte(perguntasJSON))
	s := NovoServidor(p, time.Now)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:80/", nil))
	if rec.Code != http.StatusMisdirectedRequest {
		t.Errorf("code = %d", rec.Code)
	}
}

func TestCorpoAcimaDeUmMiBERecusado(t *testing.T) {
	s, ts := novo(t)
	big := `{"itens":[{"id":"nota","decisao":"texto","texto":"` + strings.Repeat("a", MaxCorpo) + `"}]}`
	if code, _ := post(t, ts.URL+"/enviar", big); code != http.StatusRequestEntityTooLarge {
		t.Errorf("code = %d, quero 413", code)
	}
	if _, ok := esperaResultado(t, s, 50*time.Millisecond); ok {
		t.Error("corpo grande encerrou a sessão")
	}
}

func TestCabecalhosDeSegurancaEmTodaResposta(t *testing.T) {
	_, ts := novo(t)
	cases := []struct{ method, path, body string }{
		{"GET", "/", ""}, {"GET", "/app.js", ""}, {"GET", "/app.css", ""}, {"GET", "/perguntas.json", ""}, {"GET", "/nao-existe", ""},
		{"POST", "/enviar", "{"}, {"POST", "/perguntas.json", ""}, {"GET", "/enviar", ""},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(c.method, ts.URL+c.path, strings.NewReader(c.body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		for k, want := range map[string]string{"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'", "X-Content-Type-Options": "nosniff", "Cache-Control": "no-store"} {
			if got := resp.Header.Get(k); got != want {
				t.Errorf("%s %s: %s = %q", c.method, c.path, k, got)
			}
		}
	}
	rec := httptest.NewRecorder()
	novoSemRede(t).Handler().ServeHTTP(rec, httptest.NewRequest("GET", "http://x/", nil)) // refused requests carry them too
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("recusa sem cabeçalhos")
	}
}

func novoSemRede(t *testing.T) *Servidor {
	p, _ := ParsePerguntas([]byte(perguntasJSON))
	return NovoServidor(p, time.Now)
}

func TestPaginaEAtivosEPerguntasComoTexto(t *testing.T) {
	_, ts := novo(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") || !strings.Contains(string(b), "<html") {
		t.Errorf("página: %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	// R21: the agent's text never rides in the HTML; it travels as JSON (nosniff) and app.js only uses textContent (web_test.go).
	if strings.Contains(string(b), "alert(1)") {
		t.Error("o HTML da página carrega o texto do agente")
	}
	resp, err = http.Get(ts.URL + "/perguntas.json")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("content-type = %q nosniff=%q", ct, resp.Header.Get("X-Content-Type-Options"))
	}
	var got struct {
		Tema  string
		Itens []struct {
			ID, Titulo, Tipo string
			Obrigatoria      bool
		}
	}
	if err := json.Unmarshal(b, &got); err != nil || got.Tema != "Banco" || len(got.Itens) != 3 ||
		got.Itens[0].Titulo != "Qual <script>alert(1)</script> banco?" || !got.Itens[0].Obrigatoria {
		t.Errorf("perguntas.json = %s (%v)", b, err)
	}
}

// R19: the watch starts at the first /eventos connection, a reload (drop and reconnect inside the grace) does not cancel,
// and the last connection dropping for longer than the grace does.
func TestAbaFechadaCancelaERecarregarNao(t *testing.T) {
	s, ts := novo(t)
	if _, ok := esperaResultado(t, s, 200*time.Millisecond); ok {
		t.Fatal("cancelou sem nunca ter havido conexão")
	}
	fecha := abreEventos(t, ts)
	fecha() // reload: the old tab drops, the new page reconnects inside the grace period
	time.Sleep(20 * time.Millisecond)
	fecha2 := abreEventos(t, ts)
	if _, ok := esperaResultado(t, s, 250*time.Millisecond); ok {
		t.Fatal("recarregar cancelou")
	}
	outra := abreEventos(t, ts) // two tabs: closing one is not closing the form
	fecha2()
	if _, ok := esperaResultado(t, s, 250*time.Millisecond); ok {
		t.Fatal("fechar uma de duas conexões cancelou")
	}
	t0 := time.Now()
	outra()
	r, ok := esperaResultado(t, s, 2*time.Second)
	if !ok || !r.Cancelada {
		t.Fatalf("aba fechada não cancelou: %+v ok=%v", r, ok)
	}
	if d := time.Since(t0); d < 60*time.Millisecond {
		t.Errorf("cancelou antes da carência: %v", d)
	}
}

func TestEncerrarLiberaOsEventos(t *testing.T) {
	s, ts := novo(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/eventos", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	s.Encerrar()
	done := make(chan struct{})
	go func() { io.Copy(io.Discard, resp.Body); close(done) }() // the stream ends by itself once the server lets go
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("o fluxo /eventos não terminou depois de Encerrar")
	}
}

func TestEnviarSemRaceComEventos(t *testing.T) {
	s, ts := novo(t)
	abreEventos(t, ts)
	go http.Post(ts.URL+"/enviar", "application/json", strings.NewReader(envioValido))
	if r, ok := esperaResultado(t, s, 2*time.Second); !ok || r.Cancelada {
		t.Fatalf("resultado = %+v ok=%v", r, ok)
	}
}

// A timer armed by an earlier drop must not cut short the grace period of a later one.
func TestCarenciaContaDaUltimaQueda(t *testing.T) {
	s, ts := novo(t)
	abreEventos(t, ts)()
	time.Sleep(50 * time.Millisecond)
	fecha := abreEventos(t, ts)
	t0 := time.Now()
	fecha()
	if r, ok := esperaResultado(t, s, 2*time.Second); !ok || !r.Cancelada {
		t.Fatalf("resultado = %+v ok=%v", r, ok)
	}
	if d := time.Since(t0); d < 60*time.Millisecond {
		t.Errorf("a carência da última queda foi encurtada: %v", d)
	}
}

func TestEnviarRecusaItensNuloEChaveRepetida(t *testing.T) {
	s, ts := novo(t)
	for _, body := range []string{
		`{"itens":null}`,
		`{"itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}],"itens":[]}`,
		`{"itens":[{"id":"db","decisao":"escolhida","opcao_id":"my","opcao_id":"pg"}]}`,
	} {
		code, out := post(t, ts.URL+"/enviar", body)
		if code != 422 || !strings.Contains(out, `"violacoes"`) {
			t.Errorf("%s: code=%d out=%s", body, code, out)
		}
	}
	if _, out := post(t, ts.URL+"/enviar", `{"itens":null}`); !strings.Contains(out, "deve ser uma lista") {
		t.Errorf("null sem a violação de tipo: %s", out)
	}
	if _, out := post(t, ts.URL+"/enviar", `{"itens":[{"id":"db","decisao":"escolhida","opcao_id":"my","opcao_id":"pg"}]}`); !strings.Contains(out, "chave repetida") {
		t.Errorf("chave repetida sem violação: %s", out)
	}
	if _, ok := esperaResultado(t, s, 50*time.Millisecond); ok {
		t.Fatal("um envio inválido encerrou a sessão")
	}
}

// The indented stdout is what `dh decidir --validar` reads back, so it must stay within MaxBytes too.
func TestEnviarRecusaSaidaIndentadaAcimaDeUmMiB(t *testing.T) {
	p := Perguntas{Versao: Versao, Tema: "T"}
	for i := 0; i < maxItens; i++ {
		p.Itens = append(p.Itens, Item{ID: "i" + strings.Repeat("x", i%5) + string(rune('a'+i/5)) + string(rune('a'+i%5)), Titulo: "t", Tipo: TipoTexto})
	}
	s := NovoServidor(p, func() time.Time { return relogio })
	corpo := func(textos []string) []byte {
		var b strings.Builder
		b.WriteString(`{"itens":[`)
		for i, it := range p.Itens {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(`{"id":"` + it.ID + `","decisao":"texto","texto":"` + textos[i] + `"}`)
		}
		b.WriteString(`]}`)
		return []byte(b.String())
	}
	textos := make([]string, len(p.Itens))
	for i := range textos {
		textos[i] = strings.Repeat("€", 6900)
	}
	final, vs := s.montar(corpo(textos))
	if len(vs) > 0 {
		t.Fatal(vs)
	}
	deficit := MaxBytes - 100 - len(final)
	for i := range textos {
		n := min(deficit, 3000)
		textos[i] += strings.Repeat("a", n)
		deficit -= n
	}
	final, _ = s.montar(corpo(textos))
	if len(final) > MaxBytes || len(final) < MaxBytes-200 || len(corpo(textos)) > MaxCorpo {
		t.Fatalf("preparo do teste: compacto=%d corpo=%d", len(final), len(corpo(textos)))
	}
	if vs := ValidarRespostas(p, final); len(vs) > 0 {
		t.Fatalf("o compacto deveria valer: %v", vs[0])
	}
	rec := httptest.NewRecorder()
	s.mu.Lock()
	s.hosts = map[string]bool{"127.0.0.1:1": true}
	s.mu.Unlock()
	req := httptest.NewRequest("POST", "http://127.0.0.1:1/enviar", strings.NewReader(string(corpo(textos))))
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "1 MiB") {
		t.Errorf("code=%d body=%.200s", rec.Code, rec.Body.String())
	}
	if _, ok := esperaResultado(t, s, 20*time.Millisecond); ok {
		t.Error("saída grande encerrou a sessão")
	}
}

// A second cancel, or a cancel after a send, is a 409 and delivers no second result (R20).
func TestCancelarDuasVezesEDepoisDeEnviar(t *testing.T) {
	s, ts := novo(t)
	post(t, ts.URL+"/cancelar", "")
	if code, _ := post(t, ts.URL+"/cancelar", ""); code != 409 {
		t.Errorf("segundo cancelar = %d, quero 409", code)
	}
	if r, ok := esperaResultado(t, s, time.Second); !ok || !r.Cancelada {
		t.Fatalf("resultado = %+v ok=%v", r, ok)
	}
	if _, ok := esperaResultado(t, s, 50*time.Millisecond); ok {
		t.Error("segundo resultado entregue")
	}
	s2, ts2 := novo(t)
	post(t, ts2.URL+"/enviar", envioValido)
	if code, _ := post(t, ts2.URL+"/cancelar", ""); code != 409 {
		t.Errorf("cancelar depois de enviar = %d, quero 409", code)
	}
	if r, _ := esperaResultado(t, s2, time.Second); r.Cancelada {
		t.Error("o cancelar tardio virou o resultado")
	}
}

func TestSecFetchSiteDeOutroSiteERecusado(t *testing.T) {
	_, ts := novo(t)
	for sf, want := range map[string]int{"": 200, "same-origin": 200, "none": 200, "cross-site": 403, "same-site": 403, "xyz": 403} {
		for _, path := range []string{"/perguntas.json", "/"} {
			req, _ := http.NewRequest("GET", ts.URL+path, nil)
			if sf != "" {
				req.Header.Set("Sec-Fetch-Site", sf)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != want {
				t.Errorf("Sec-Fetch-Site %q em %s = %d, quero %d", sf, path, resp.StatusCode, want)
			}
		}
	}
	// A cross-site /eventos must not count as an open tab.
	s, ts2 := novo(t)
	req, _ := http.NewRequest("GET", ts2.URL+"/eventos", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("/eventos cross-site = %d", resp.StatusCode)
	}
	abreEventos(t, ts2)()
	if r, ok := esperaResultado(t, s, 2*time.Second); !ok || !r.Cancelada {
		t.Errorf("a conexão própria deveria vigiar: %+v ok=%v", r, ok)
	}
}

func TestEncerrarDevolveOEnvioPendenteERecusaOSeguinte(t *testing.T) {
	s, ts := novo(t)
	post(t, ts.URL+"/enviar", envioValido)
	r, ok := s.Encerrar()
	if !ok || r.Cancelada || r.JSON == nil {
		t.Fatalf("Encerrar = %+v ok=%v", r, ok)
	}
	if _, ok := s.Encerrar(); ok {
		t.Error("o resultado saiu duas vezes")
	}
	if code, _ := post(t, ts.URL+"/enviar", envioValido); code != 409 {
		t.Errorf("envio depois de Encerrar = %d", code)
	}
}

// The cap counts the final newline the command prints: n+1 bytes pass a cap of n+1 and fail a cap of n.
func TestSaidaNoLimiteContaONewlineFinal(t *testing.T) {
	envio := func(teto int) (int, int) {
		old := tetoSaida
		tetoSaida = teto
		defer func() { tetoSaida = old }()
		s, ts := novo(t)
		code, _ := post(t, ts.URL+"/enviar", `{"itens":[{"id":"db","decisao":"escolhida","opcao_id":"pg"}]}`)
		r, _ := esperaResultado(t, s, 20*time.Millisecond)
		return code, len(r.JSON)
	}
	code, n := envio(MaxBytes)
	if code != 200 || n == 0 {
		t.Fatalf("envio base: code=%d n=%d", code, n)
	}
	if code, _ := envio(n + 1); code != 200 {
		t.Errorf("n+1 deveria passar, code=%d", code)
	}
	if code, _ := envio(n); code != 422 {
		t.Errorf("n com newline deveria falhar, code=%d", code)
	}
}
