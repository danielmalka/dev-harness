package decidir

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
	"unicode"
)

type walker struct {
	vs []Violacao
}

func (w *walker) add(caminho, msg string) { w.vs = append(w.vs, viol(caminho, msg)) }

// viol builds a violation; keys and values come from the file, so control characters (an ESC reaching the terminal) are escaped.
func viol(caminho, msg string) Violacao { return Violacao{clean(caminho), clean(msg)} }

func clean(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			if r > 0xFFFF {
				fmt.Fprintf(&b, `\U%08x`, r)
			} else {
				fmt.Fprintf(&b, `\u%04x`, r)
			}
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func join(base, campo string) string {
	if base == "" {
		return campo
	}
	return base + "." + campo
}

// readJSON decodes one JSON value; a file above MaxBytes or with trailing data is refused.
func readJSON(dados []byte) (any, error) {
	if len(dados) > MaxBytes {
		return nil, fmt.Errorf("arquivo acima de 1 MiB")
	}
	dec := json.NewDecoder(bytes.NewReader(dados))
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("JSON inválido: %v", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("JSON inválido: há texto depois do valor")
	}
	return v, nil
}

// dupKeys lists every key repeated inside one object (the decoder into a map would keep the last value silently).
// The data already decoded as valid JSON, so token errors cannot happen here.
func dupKeys(dados []byte) []Violacao {
	var vs []Violacao
	var walk func(dec *json.Decoder, caminho string)
	walk = func(dec *json.Decoder, caminho string) {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		switch tok {
		case json.Delim('{'):
			seen := map[string]bool{}
			for dec.More() {
				k, _ := dec.Token()
				key, _ := k.(string)
				if seen[key] {
					at := caminho
					if at == "" {
						at = "(raiz)"
					}
					vs = append(vs, viol(at, fmt.Sprintf("chave repetida %q", key)))
				}
				seen[key] = true
				walk(dec, join(caminho, key))
			}
			dec.Token() // closing brace
		case json.Delim('['):
			for i := 0; dec.More(); i++ {
				walk(dec, fmt.Sprintf("%s[%d]", caminho, i))
			}
			dec.Token() // closing bracket
		}
	}
	walk(json.NewDecoder(bytes.NewReader(dados)), "")
	return vs
}

// object checks v is an object whose keys are all in allowed (an unknown field is an error, R9).
func (w *walker) object(v any, caminho string, allowed ...string) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		if caminho == "" {
			caminho = "(raiz)"
		}
		w.add(caminho, tipoObjeto)
		return nil, false
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !contains(allowed, k) {
			w.add(join(caminho, k), "campo desconhecido")
		}
	}
	return m, true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// str reads a string field, reporting a missing required one, a wrong type or a length above max (in runes).
func (w *walker) str(m map[string]any, campo, base string, required bool, max int) (string, bool) {
	caminho := join(base, campo)
	v, present := m[campo]
	if !present {
		if required {
			w.add(caminho, campoObrigat)
		}
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		w.add(caminho, tipoTextoMsg)
		return "", false
	}
	if max > 0 && runes(s) > max {
		w.add(caminho, fmt.Sprintf("passa de %d caracteres", max))
		return s, false
	}
	return s, true
}

// nonEmpty is a required string field that must not be empty or only spaces.
func (w *walker) nonEmpty(m map[string]any, campo, base string, max int) string {
	s, ok := w.str(m, campo, base, true, max)
	if ok && strings.TrimSpace(s) == "" {
		w.add(join(base, campo), tipoNaoVazio)
	}
	return s
}

func (w *walker) id(m map[string]any, base string) (string, bool) {
	s, ok := w.str(m, "id", base, true, 0)
	if ok && !idPattern.MatchString(s) {
		w.add(join(base, "id"), "deve casar [a-z0-9_-] com 1 a 40 caracteres")
		return s, false
	}
	return s, ok
}

func (w *walker) versao(m map[string]any, base string) {
	v, present := m["versao"]
	if !present {
		w.add(join(base, "versao"), "campo obrigatório; este dh lê a versão 1")
		return
	}
	if f, ok := v.(float64); !ok || f != Versao {
		w.add(join(base, "versao"), fmt.Sprintf("versão desconhecida (%v); este dh lê a versão 1", v))
	}
}

func (w *walker) tema(m map[string]any) string {
	s, ok := w.str(m, "tema", "", true, maxTema)
	if !ok {
		return s
	}
	if strings.TrimSpace(s) == "" {
		w.add("tema", tipoNaoVazio)
	} else if _, err := Slug(s); err != nil {
		w.add("tema", err.Error())
	}
	return s
}

// ParsePerguntas validates a questions file and returns it; the result is usable only when there is no violation.
func ParsePerguntas(dados []byte) (Perguntas, []Violacao) {
	var p Perguntas
	raw, err := readJSON(dados)
	if err != nil {
		return p, []Violacao{viol("(arquivo)", err.Error())}
	}
	w := &walker{vs: dupKeys(dados)}
	m, ok := w.object(raw, "", "versao", "tema", "contexto", "itens")
	if !ok {
		return p, w.vs
	}
	w.versao(m, "")
	p.Versao = Versao
	p.Tema = w.tema(m)
	p.Contexto, _ = w.str(m, "contexto", "", false, maxLongo)
	lista, present := m["itens"]
	if !present {
		w.add("itens", campoObrigat)
		return p, w.vs
	}
	itens, ok := lista.([]any)
	switch {
	case !ok:
		w.add("itens", tipoListaMsg)
	case len(itens) < 1 || len(itens) > maxItens:
		w.add("itens", fmt.Sprintf("deve ter de 1 a %d itens (tem %d)", maxItens, len(itens)))
	}
	seen := map[string]bool{}
	for i, raw := range itens {
		p.Itens = append(p.Itens, w.item(raw, fmt.Sprintf("itens[%d]", i), seen))
	}
	return p, w.vs
}

func (w *walker) item(raw any, base string, seen map[string]bool) Item {
	var it Item
	m, ok := w.object(raw, base, "id", "titulo", "contexto", "tipo", "opcoes", "recomendacao", "obrigatoria")
	if !ok {
		return it
	}
	if it.ID, ok = w.id(m, base); ok {
		if seen[it.ID] {
			w.add(join(base, "id"), fmt.Sprintf("id repetido: %q", it.ID))
		}
		seen[it.ID] = true
	}
	it.Titulo = w.nonEmpty(m, "titulo", base, maxTitulo)
	it.Contexto, _ = w.str(m, "contexto", base, false, maxLongo)
	it.Recomendacao, _ = w.str(m, "recomendacao", base, false, maxLongo)
	if v, present := m["obrigatoria"]; !present {
		w.add(join(base, "obrigatoria"), campoObrigat)
	} else if it.Obrigatoria, ok = v.(bool); !ok {
		w.add(join(base, "obrigatoria"), tipoBoolMsg)
	}
	tipo, present := w.str(m, "tipo", base, true, 0)
	switch {
	case !present:
	case tipo == TipoEscolha || tipo == TipoMultipla || tipo == TipoOAR || tipo == TipoTexto:
		it.Tipo = tipo
	default:
		w.add(join(base, "tipo"), fmt.Sprintf("tipo inválido %q: use escolha, multipla, ok_ajustar_rejeitar ou texto", tipo))
	}
	w.opcoes(m, base, &it)
	return it
}

func (w *walker) opcoes(m map[string]any, base string, it *Item) {
	caminho := join(base, "opcoes")
	raw, present := m["opcoes"]
	withOptions := it.Tipo == TipoEscolha || it.Tipo == TipoMultipla
	if !present {
		if withOptions {
			w.add(caminho, fmt.Sprintf("campo obrigatório em %s: de %d a %d opções", it.Tipo, minOpcoes, maxOpcoes))
		}
		return
	}
	if it.Tipo == TipoOAR || it.Tipo == TipoTexto {
		w.add(caminho, "não é permitido em "+it.Tipo)
		return
	}
	list, ok := raw.([]any)
	if !ok {
		w.add(caminho, tipoListaMsg)
		return
	}
	if withOptions && (len(list) < minOpcoes || len(list) > maxOpcoes) {
		w.add(caminho, fmt.Sprintf("deve ter de %d a %d opções (tem %d)", minOpcoes, maxOpcoes, len(list)))
	}
	seen := map[string]bool{}
	for i, raw := range list {
		ob := fmt.Sprintf("%s[%d]", caminho, i)
		om, ok := w.object(raw, ob, "id", "rotulo", "descricao")
		if !ok {
			continue
		}
		var o Opcao
		if o.ID, ok = w.id(om, ob); ok {
			if seen[o.ID] {
				w.add(join(ob, "id"), fmt.Sprintf("id repetido: %q", o.ID))
			}
			seen[o.ID] = true
		}
		o.Rotulo = w.nonEmpty(om, "rotulo", ob, maxRotulo)
		o.Descricao, _ = w.str(om, "descricao", ob, false, maxLongo)
		it.Opcoes = append(it.Opcoes, o)
	}
}

// ValidarRespostas lists every violation of an answers file against its (valid) questions; empty means valid.
func ValidarRespostas(p Perguntas, dados []byte) []Violacao {
	raw, err := readJSON(dados)
	if err != nil {
		return []Violacao{viol("(arquivo)", err.Error())}
	}
	w := &walker{vs: dupKeys(dados)}
	m, ok := w.object(raw, "", "versao", "tema", "respondido_em", "itens")
	if !ok {
		return w.vs
	}
	w.versao(m, "")
	if tema, ok := w.str(m, "tema", "", true, 0); ok && tema != p.Tema {
		w.add("tema", fmt.Sprintf("deve ser igual ao das perguntas (%q)", p.Tema))
	}
	if s, ok := w.str(m, "respondido_em", "", true, 0); ok {
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			w.add("respondido_em", "deve ser RFC 3339 com fuso, como 2026-12-16T10:00:00-03:00")
		}
	}
	lista, present := m["itens"]
	if !present {
		w.add("itens", campoObrigat)
		return w.vs
	}
	itens, ok := lista.([]any)
	if !ok {
		w.add("itens", tipoListaMsg)
		return w.vs
	}
	byID := map[string]Item{}
	for _, it := range p.Itens {
		byID[it.ID] = it
	}
	answered := map[string]bool{}
	for i, raw := range itens {
		base := fmt.Sprintf("itens[%d]", i)
		im, ok := w.object(raw, base, "id", "decisao", "opcao_id", "opcao_ids", "texto")
		if !ok {
			continue
		}
		id, ok := w.str(im, "id", base, true, 0)
		if !ok {
			continue
		}
		it, known := byID[id]
		switch {
		case !known:
			w.add(join(base, "id"), fmt.Sprintf("item inexistente: %q", id))
			continue
		case answered[id]:
			w.add(join(base, "id"), fmt.Sprintf("item respondido mais de uma vez: %q", id))
			continue
		}
		answered[id] = true
		w.resposta(im, base, it)
	}
	for i, it := range p.Itens {
		if it.Obrigatoria && !answered[it.ID] {
			w.add("itens", fmt.Sprintf("falta responder o item obrigatório %q (perguntas itens[%d])", it.ID, i))
		}
	}
	return w.vs
}

func (w *walker) resposta(m map[string]any, base string, it Item) {
	decisao, ok := w.str(m, "decisao", base, true, 0)
	if !ok {
		return
	}
	var allowed []string
	switch it.Tipo {
	case TipoEscolha, TipoMultipla:
		allowed = []string{DecisaoEscolhida}
	case TipoOAR:
		allowed = []string{DecisaoOK, DecisaoAjustar, DecisaoRejeitar}
	case TipoTexto:
		allowed = []string{DecisaoTexto}
	}
	if !it.Obrigatoria {
		allowed = append(allowed, DecisaoPulada)
	}
	if !contains(allowed, decisao) {
		w.add(join(base, "decisao"), fmt.Sprintf("%q não vale para o item %q (%s); use %s", decisao, it.ID, it.Tipo, strings.Join(allowed, ", ")))
		return
	}
	_, hasID := m["opcao_id"]
	_, hasIDs := m["opcao_ids"]
	_, hasTexto := m["texto"]
	switch decisao {
	case DecisaoEscolhida:
		if it.Tipo == TipoEscolha {
			w.forbid(hasIDs, base, "opcao_ids", "só vale em multipla")
			w.opcaoID(m, base, it)
		} else {
			w.forbid(hasID, base, "opcao_id", "só vale em escolha")
			w.opcaoIDs(m, base, it)
		}
	default:
		w.forbid(hasID, base, "opcao_id", "só vale com a decisão escolhida")
		w.forbid(hasIDs, base, "opcao_ids", "só vale com a decisão escolhida")
	}
	switch decisao {
	case DecisaoAjustar, DecisaoRejeitar, DecisaoTexto:
		s, ok := w.str(m, "texto", base, false, maxTextoResp)
		if decisao != DecisaoRejeitar && (!hasTexto || ok && strings.TrimSpace(s) == "") {
			w.add(join(base, "texto"), "deve vir preenchido com a decisão "+decisao)
		}
	default:
		w.forbid(hasTexto, base, "texto", "só vale com ajustar, rejeitar e texto")
	}
}

func (w *walker) forbid(present bool, base, campo, why string) {
	if present {
		w.add(join(base, campo), "não é permitido: "+why)
	}
}

func (w *walker) opcaoID(m map[string]any, base string, it Item) {
	if s, ok := w.str(m, "opcao_id", base, true, 0); ok && !hasOption(it, s) {
		w.add(join(base, "opcao_id"), fmt.Sprintf("o item %q não tem a opção %q", it.ID, s))
	}
}

func (w *walker) opcaoIDs(m map[string]any, base string, it Item) {
	caminho := join(base, "opcao_ids")
	raw, present := m["opcao_ids"]
	if !present {
		w.add(caminho, campoObrigat)
		return
	}
	list, ok := raw.([]any)
	if !ok {
		w.add(caminho, tipoListaMsg)
		return
	}
	if len(list) < 1 || len(list) > len(it.Opcoes) {
		w.add(caminho, fmt.Sprintf("deve ter de 1 a %d opções (tem %d)", len(it.Opcoes), len(list)))
	}
	seen := map[string]bool{}
	for i, v := range list {
		c := fmt.Sprintf("%s[%d]", caminho, i)
		s, ok := v.(string)
		switch {
		case !ok:
			w.add(c, tipoTextoMsg)
		case !hasOption(it, s):
			w.add(c, fmt.Sprintf("o item %q não tem a opção %q", it.ID, s))
		case seen[s]:
			w.add(c, fmt.Sprintf("opção repetida: %q", s))
		}
		seen[s] = true
	}
}

func hasOption(it Item, id string) bool {
	for _, o := range it.Opcoes {
		if o.ID == id {
			return true
		}
	}
	return false
}
