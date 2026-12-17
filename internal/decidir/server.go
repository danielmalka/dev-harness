package decidir

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

// MaxCorpo is the largest POST body the server reads.
const MaxCorpo = 1 << 20

// CarenciaPadrao is how long the server waits, after the last /eventos connection drops, before it treats the tab as closed
// (R19): a page reload reconnects well inside it.
const CarenciaPadrao = 3 * time.Second

// Resposta is the outcome of a session: the validated respostas.json (indented) when the owner sent, Cancelada otherwise.
type Resposta struct {
	JSON      []byte
	Cancelada bool
}

// Servidor is the local HTTP side of `dh decidir`. Handler is testable with httptest; Resultado delivers one Resposta.
type Servidor struct {
	p         Perguntas
	perguntas []byte
	agora     func() time.Time
	carencia  time.Duration
	resultado chan Resposta
	done      chan struct{}

	mu    sync.Mutex
	hosts map[string]bool
	fim   bool
	conns int
	gen   int
}

// NovoServidor builds a server for validated questions; agora stamps respondido_em.
func NovoServidor(p Perguntas, agora func() time.Time) *Servidor {
	return &Servidor{
		p: p, perguntas: marshal(wirePerguntas(p)), agora: agora, carencia: CarenciaPadrao,
		resultado: make(chan Resposta, 1), done: make(chan struct{}), hosts: map[string]bool{},
	}
}

// DefinirEndereco sets the only address the server answers to: Host must be that 127.0.0.1:<porta> or localhost:<porta>.
// Until it is called every request is refused.
func (s *Servidor) DefinirEndereco(addr string) error {
	i := strings.LastIndexByte(addr, ':')
	if i < 0 {
		return fmt.Errorf("endereço sem porta: %q", addr)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hosts = map[string]bool{"127.0.0.1" + addr[i:]: true, "localhost" + addr[i:]: true}
	return nil
}

// DefinirCarencia replaces the grace period of R19 (tests use a short one).
func (s *Servidor) DefinirCarencia(d time.Duration) {
	s.mu.Lock()
	s.carencia = d
	s.mu.Unlock()
}

// Resultado delivers the single outcome of the session.
// tetoSaida caps the printed answers, newline included; a variable so a test can lower it.
var tetoSaida = MaxBytes

func (s *Servidor) Resultado() <-chan Resposta { return s.resultado }

// Encerrar closes the session under the same lock as the send, so a POST that arrives later gets 409 and one already inside
// finishes first. It releases the /eventos connections so a Shutdown does not wait for them, and returns the outcome that
// nobody has read yet (ok false when the caller already took it).
func (s *Servidor) Encerrar() (r Resposta, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.terminar(Resposta{Cancelada: true})
	select {
	case r = <-s.resultado:
		return r, true
	default:
		return Resposta{}, false
	}
}

// terminar records the outcome once; the caller holds s.mu.
func (s *Servidor) terminar(r Resposta) {
	if s.fim {
		return
	}
	s.fim = true
	close(s.done)
	s.resultado <- r
}

// Handler returns the routes of the form; every response carries the security headers.
func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.ativo("index.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET /app.js", s.ativo("app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /app.css", s.ativo("app.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /perguntas.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(s.perguntas)
	})
	mux.HandleFunc("POST /enviar", s.enviar)
	mux.HandleFunc("POST /cancelar", s.cancelar)
	mux.HandleFunc("GET /eventos", s.eventos)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		s.mu.Lock()
		okHost := s.hosts[strings.ToLower(r.Host)]
		s.mu.Unlock()
		if !okHost {
			http.Error(w, "host não permitido", http.StatusMisdirectedRequest)
			return
		}
		// A cross-site frame, image or fetch of a GET route (no Origin) still announces itself; a client without the header passes.
		if sf := r.Header.Get("Sec-Fetch-Site"); sf != "" && sf != "same-origin" && sf != "none" {
			http.Error(w, "requisição de outro site", http.StatusForbidden)
			return
		}
		// A browser sends Origin on every cross-site POST; the page of this server sends its own.
		if o := r.Header.Get("Origin"); o != "" && !strings.EqualFold(o, "http://"+r.Host) {
			http.Error(w, "origem não permitida", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Servidor) ativo(nome, tipo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dados, err := fs.ReadFile(webFS, "web/"+nome)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", tipo)
		w.Write(dados)
	}
}

type violacaoJSON struct {
	Caminho  string `json:"caminho"`
	Mensagem string `json:"mensagem"`
}

func responderViolacoes(w http.ResponseWriter, vs []Violacao) {
	out := make([]violacaoJSON, len(vs))
	for i, v := range vs {
		out[i] = violacaoJSON(v)
	}
	escrever(w, http.StatusUnprocessableEntity, map[string]any{"violacoes": out})
}

func escrever(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(marshal(v))
}

func (s *Servidor) cancelar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.fim {
		s.mu.Unlock()
		escrever(w, http.StatusConflict, map[string]any{"erro": "a sessão já terminou"})
		return
	}
	s.terminar(Resposta{Cancelada: true})
	s.mu.Unlock()
	escrever(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Servidor) enviar(w http.ResponseWriter, r *http.Request) {
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxCorpo))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		escrever(w, http.StatusRequestEntityTooLarge, map[string]any{"erro": "corpo acima de 1 MiB"})
		return
	}
	if err != nil {
		escrever(w, http.StatusBadRequest, map[string]any{"erro": "corpo ilegível"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fim {
		escrever(w, http.StatusConflict, map[string]any{"erro": "a sessão já terminou ou já recebeu um envio"})
		return
	}
	final, vs := s.montar(corpo)
	if len(vs) == 0 {
		vs = ValidarRespostas(s.p, final)
	}
	if len(vs) > 0 {
		responderViolacoes(w, vs)
		return
	}
	var ind bytes.Buffer
	if err := json.Indent(&ind, final, "", "  "); err != nil {
		escrever(w, http.StatusInternalServerError, map[string]any{"erro": err.Error()})
		return
	}
	if ind.Len()+1 > tetoSaida { // the output plus its final newline is what a later --validar reads back, and readJSON refuses a file above MaxBytes
		responderViolacoes(w, []Violacao{viol("(corpo)", "o respostas.json indentado passa de 1 MiB")})
		return
	}
	s.terminar(Resposta{JSON: ind.Bytes()})
	escrever(w, http.StatusOK, map[string]any{"ok": true})
}

// montar turns the page body `{"itens":[...]}` into a whole respostas.json: it adds versao, tema and respondido_em, fills the
// optional items left out with `pulada` and orders the items as the questions. Anything else is left to ValidarRespostas.
func (s *Servidor) montar(corpo []byte) ([]byte, []Violacao) {
	var in map[string]json.RawMessage
	if err := json.Unmarshal(corpo, &in); err != nil || in == nil {
		return nil, []Violacao{viol("(corpo)", "deve ser um objeto JSON com itens")}
	}
	vs := dupKeys(corpo) // the map above would keep the last of a repeated key silently
	for k := range in {
		if k != "itens" {
			vs = append(vs, viol(k, "campo desconhecido"))
		}
	}
	var itens []json.RawMessage
	if raw, ok := in["itens"]; !ok {
		vs = append(vs, viol("itens", campoObrigat))
	} else if string(raw) == "null" {
		vs = append(vs, viol("itens", tipoListaMsg))
	} else if err := json.Unmarshal(raw, &itens); err != nil {
		vs = append(vs, viol("itens", tipoListaMsg))
	}
	if len(vs) > 0 {
		sort.Slice(vs, func(i, j int) bool { return vs[i].Caminho < vs[j].Caminho })
		return nil, vs
	}
	pos := map[string]int{}
	for i, it := range s.p.Itens {
		pos[it.ID] = i
	}
	rank := func(raw json.RawMessage) int { // unknown or malformed items go last, where the validator names them
		var o struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &o) != nil {
			return len(pos)
		}
		if i, ok := pos[o.ID]; ok {
			return i
		}
		return len(pos)
	}
	answered := map[int]bool{}
	for _, raw := range itens {
		answered[rank(raw)] = true
	}
	for i, it := range s.p.Itens {
		if !answered[i] && !it.Obrigatoria {
			itens = append(itens, marshal(struct {
				ID      string `json:"id"`
				Decisao string `json:"decisao"`
			}{it.ID, DecisaoPulada}))
		}
	}
	sort.SliceStable(itens, func(i, j int) bool { return rank(itens[i]) < rank(itens[j]) })
	return marshal(struct {
		Versao       int               `json:"versao"`
		Tema         string            `json:"tema"`
		RespondidoEm string            `json:"respondido_em"`
		Itens        []json.RawMessage `json:"itens"`
	}{Versao, s.p.Tema, s.agora().Format(time.RFC3339), itens}), nil
}

// eventos is the "tab open" signal of R19: the page holds this stream while it is open. The watch starts at the first
// connection; when the last one drops and none returns within the grace period, the session ends cancelled.
func (s *Servidor) eventos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.fim {
		s.mu.Unlock()
		return
	}
	s.conns++
	s.gen++
	s.mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, "retry: 1000\n\n")
	if http.NewResponseController(w).Flush() == nil {
		select {
		case <-r.Context().Done():
		case <-s.done:
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conns--
	s.gen++
	if s.conns > 0 || s.fim {
		return
	}
	gen := s.gen
	time.AfterFunc(s.carencia, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.gen == gen && s.conns == 0 {
			s.terminar(Resposta{Cancelada: true})
		}
	})
}

func marshal(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return bytes.TrimRight(b.Bytes(), "\n")
}

type wireOpcao struct {
	ID        string `json:"id"`
	Rotulo    string `json:"rotulo"`
	Descricao string `json:"descricao,omitempty"`
}

type wireItem struct {
	ID           string      `json:"id"`
	Titulo       string      `json:"titulo"`
	Contexto     string      `json:"contexto,omitempty"`
	Tipo         string      `json:"tipo"`
	Opcoes       []wireOpcao `json:"opcoes,omitempty"`
	Recomendacao string      `json:"recomendacao,omitempty"`
	Obrigatoria  bool        `json:"obrigatoria"`
}

type wireP struct {
	Versao   int        `json:"versao"`
	Tema     string     `json:"tema"`
	Contexto string     `json:"contexto,omitempty"`
	Itens    []wireItem `json:"itens"`
}

func wirePerguntas(p Perguntas) wireP {
	w := wireP{Versao: p.Versao, Tema: p.Tema, Contexto: p.Contexto, Itens: make([]wireItem, len(p.Itens))}
	for i, it := range p.Itens {
		wi := wireItem{it.ID, it.Titulo, it.Contexto, it.Tipo, nil, it.Recomendacao, it.Obrigatoria}
		for _, o := range it.Opcoes {
			wi.Opcoes = append(wi.Opcoes, wireOpcao(o))
		}
		w.Itens[i] = wi
	}
	return w
}
