package decidir

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func asset(t *testing.T, name string) string {
	t.Helper()
	b, err := fs.ReadFile(webFS, "web/"+name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func externa(u string) bool {
	u = strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "//") || strings.Contains(u, "://")
}

var (
	reAttrURL = regexp.MustCompile(`(?i)\b(?:src|href|action|poster|srcset|data)\s*=\s*(?:["']([^"']*)["']|([^\s"'>]+))`)
	reCSSURL  = regexp.MustCompile(`(?i)url\(\s*["']?([^)"']*)`)
	reImport  = regexp.MustCompile(`(?i)@import\s+(?:url\()?\s*["']?([^)"';\s]*)|\bimport\s*\(?\s*["']([^"']*)`)
	reJSURL   = regexp.MustCompile(`(?:fetch|EventSource|WebSocket|XMLHttpRequest|open|importScripts|sendBeacon)\s*\(\s*(?:[^,)'"]*,\s*)?["'` + "`" + `]([^"'` + "`" + `]*)`)
	reQuoted  = regexp.MustCompile(`["'(]\s*//`)
)

// R22: no external URL (http://, https://, //) in src/href/url()/import or in a network call of any embedded asset.
func TestAtivosEmbutidosSemURLExterna(t *testing.T) {
	ents, err := fs.ReadDir(webFS, "web")
	if err != nil || len(ents) == 0 {
		t.Fatalf("web vazio: %v", err)
	}
	for _, e := range ents {
		s := asset(t, e.Name())
		for _, re := range []*regexp.Regexp{reAttrURL, reCSSURL, reImport, reJSURL} {
			for _, m := range re.FindAllStringSubmatch(s, -1) {
				for _, u := range m[1:] {
					if externa(u) {
						t.Errorf("%s: URL externa %q", e.Name(), u)
					}
				}
			}
		}
		for _, bad := range []string{"http://", "https://"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s contém %q", e.Name(), bad)
			}
		}
		if reQuoted.MatchString(s) {
			t.Errorf("%s contém URL relativa ao protocolo (//)", e.Name())
		}
	}
	if len(reAttrURL.FindAllString(asset(t, "index.html"), -1)) < 2 {
		t.Error("o teste não achou o link e o script do index.html: regex quebrada")
	}
}

var (
	reTabHTML  = regexp.MustCompile(`(?i)\btabindex\s*=\s*["']?\s*(-?\d+)`)
	reTabJS    = regexp.MustCompile(`(?i)\btabindex["']?\s*(?:=|,)\s*["']?\s*(-?\d+)`)
	reTagHTML  = regexp.MustCompile(`(?is)<(input|textarea)\b[^>]*>`)
	reInputJS  = regexp.MustCompile(`(?:const|let|var)\s+(\w+)\s*=\s*document\.createElement\(\s*['"](input|textarea)['"]\s*\)`)
	rePreHTML  = regexp.MustCompile(`(?i)<[^>]*\s(checked|selected|value)\b[^>]*>`)
	rePreJS    = regexp.MustCompile(`(?i)\.(checked|selected|value|defaultValue|defaultChecked|defaultSelected)\s*=[^=]|setAttribute\(\s*['"](checked|selected|value)['"]`)
	reInline   = regexp.MustCompile(`(?is)<script\b[^>]*>(.*?)</script>`)
	reStyleAtr = regexp.MustCompile(`(?i)\sstyle\s*=`)
	reHandler  = regexp.MustCompile(`(?i)<[^>]*\son[a-z]+\s*=`)
	reForbid   = regexp.MustCompile(`\.(innerHTML|outerHTML)\b|insertAdjacentHTML|document\.write(ln)?\b|\beval\s*\(|new\s+Function\b|\bFunction\s*\(|setAttribute\(\s*['"](style|on\w+)['"]`)
)

func positivo(t *testing.T, onde string, re *regexp.Regexp, s string) {
	t.Helper()
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if n, _ := strconv.Atoi(m[1]); n > 0 {
			t.Errorf("%s: tabindex positivo em %q", onde, m[0])
		}
	}
}

// R24: no positive tabindex, in the HTML or in what app.js creates.
func TestSemTabindexPositivo(t *testing.T) {
	html, js := asset(t, "index.html"), asset(t, "app.js")
	positivo(t, "index.html", reTabHTML, html)
	positivo(t, "app.js", reTabJS, js)
	if !reTabHTML.MatchString(html) {
		t.Error("o teste não achou nenhum tabindex no HTML: regex quebrada")
	}
	for _, m := range regexp.MustCompile(`(?i)\.tabIndex\s*=\s*(-?\d+)`).FindAllStringSubmatch(js, -1) {
		if n, _ := strconv.Atoi(m[1]); n > 0 {
			t.Errorf("app.js: tabIndex positivo em %q", m[0])
		}
	}
}

// R24/R25: every input/textarea has a label bound to it, in the HTML and in what app.js builds.
func TestControlesComRotuloLigado(t *testing.T) {
	html, js := asset(t, "index.html"), asset(t, "app.js")
	for _, tag := range reTagHTML.FindAllString(html, -1) {
		id := regexp.MustCompile(`(?i)\bid\s*=\s*["']([^"']+)`).FindStringSubmatch(tag)
		if id == nil || !regexp.MustCompile(`(?i)<label[^>]*\bfor\s*=\s*["']`+regexp.QuoteMeta(id[1])+`["']`).MatchString(html) {
			t.Errorf("index.html: %s sem label ligado", tag)
		}
	}
	vars := reInputJS.FindAllStringSubmatch(js, -1)
	if len(vars) != 2 {
		t.Fatalf("app.js cria %d input/textarea, esperava 2 (opcao e campoTexto): atualize o teste", len(vars))
	}
	for _, v := range vars {
		x := regexp.QuoteMeta(v[1])
		if !regexp.MustCompile(`\b` + x + `\.id\s*=`).MatchString(js) {
			t.Errorf("app.js: %s (%s) sem id", v[1], v[2])
		}
		if !regexp.MustCompile(`\.htmlFor\s*=\s*` + x + `\.id\b`).MatchString(js) {
			t.Errorf("app.js: %s (%s) sem label.htmlFor ligado ao id", v[1], v[2])
		}
	}
	if strings.Count(js, ".htmlFor") != len(vars) {
		t.Errorf("app.js: %d htmlFor para %d controles", strings.Count(js, ".htmlFor"), len(vars))
	}
}

// R23: nothing is pre-selected or pre-filled, in the HTML or by app.js.
func TestNadaPreSelecionadoNemPreenchido(t *testing.T) {
	if m := rePreHTML.FindString(asset(t, "index.html")); m != "" {
		t.Errorf("index.html pré-preenche: %s", m)
	}
	if m := rePreJS.FindString(asset(t, "app.js")); m != "" {
		t.Errorf("app.js pré-preenche: %s", m)
	}
}

// R21 (the protection itself): the agent's text reaches the DOM only as text, so app.js may not use any API that parses HTML or code.
func TestAppJSSemHTMLDinamico(t *testing.T) {
	js := asset(t, "app.js")
	if m := reForbid.FindString(js); m != "" {
		t.Errorf("app.js usa %q", m)
	}
	if !strings.Contains(js, "textContent") {
		t.Error("app.js não usa textContent: regex ou ativo mudou")
	}
	if strings.Contains(asset(t, "index.html"), "<script>alert") {
		t.Error("index.html carrega o texto do agente")
	}
}

// R24/R22: pt-BR, an announced error region, nothing inline.
func TestIndexPtBRAriaLiveESemInline(t *testing.T) {
	html := asset(t, "index.html")
	if !regexp.MustCompile(`(?i)<html[^>]*\slang="pt-BR"`).MatchString(html) {
		t.Error(`falta <html lang="pt-BR">`)
	}
	if !regexp.MustCompile(`id="violacoes"[^>]*aria-live=|aria-live="[a-z]+"[^>]*id="violacoes"`).MatchString(html) {
		t.Error("a região de violações não tem aria-live")
	}
	for _, m := range reInline.FindAllStringSubmatch(html, -1) {
		if strings.TrimSpace(m[1]) != "" {
			t.Errorf("script inline: %.40s", m[1])
		}
	}
	if reStyleAtr.MatchString(html) || strings.Contains(strings.ToLower(html), "<style") {
		t.Error("estilo inline no HTML")
	}
	if reHandler.MatchString(html) {
		t.Error("manipulador de evento inline no HTML")
	}
}
