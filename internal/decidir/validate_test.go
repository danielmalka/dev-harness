package decidir

import (
	"fmt"
	"strings"
	"testing"
)

const baseItens = `[
 {"id":"db","titulo":"T","tipo":"escolha","obrigatoria":true,"opcoes":[{"id":"a","rotulo":"A"},{"id":"b","rotulo":"B"}]},
 {"id":"mu","titulo":"T","tipo":"multipla","obrigatoria":false,"opcoes":[{"id":"x","rotulo":"X"},{"id":"y","rotulo":"Y"},{"id":"z","rotulo":"Z"}]},
 {"id":"pl","titulo":"T","tipo":"ok_ajustar_rejeitar","obrigatoria":false},
 {"id":"tx","titulo":"T","tipo":"texto","obrigatoria":false}]`

func doc(tema, itens string) string {
	return fmt.Sprintf(`{"versao":1,"tema":%q,"itens":%s}`, tema, itens)
}

// has reports whether some violation is at caminho and mentions msg.
func has(vs []Violacao, caminho, msg string) bool {
	for _, v := range vs {
		if v.Caminho == caminho && strings.Contains(v.Mensagem, msg) {
			return true
		}
	}
	return false
}

func TestValidarPerguntas(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	opts := func(n int) string {
		var o []string
		for i := range n {
			o = append(o, fmt.Sprintf(`{"id":"o%d","rotulo":"R"}`, i))
		}
		return "[" + strings.Join(o, ",") + "]"
	}
	item := func(extra string) string {
		return `[{"id":"i","titulo":"T","obrigatoria":true,` + extra + `}]`
	}
	cases := []struct{ name, in, path, msg string }{
		{"versao ausente", `{"tema":"t","itens":` + baseItens + `}`, "versao", "este dh lê a versão 1"},
		{"versao 2", `{"versao":2,"tema":"t","itens":` + baseItens + `}`, "versao", "este dh lê a versão 1"},
		{"campo desconhecido na raiz", `{"versao":1,"tema":"t","itens":` + baseItens + `,"x":1}`, "x", "campo desconhecido"},
		{"campo desconhecido no item", doc("t", item(`"tipo":"texto","oops":1`)), "itens[0].oops", "campo desconhecido"},
		{"campo desconhecido na opção", doc("t", item(`"tipo":"escolha","opcoes":[{"id":"a","rotulo":"A","x":1},{"id":"b","rotulo":"B"}]`)), "itens[0].opcoes[0].x", "campo desconhecido"},
		{"id de item repetido", doc("t", `[{"id":"i","titulo":"T","tipo":"texto","obrigatoria":true},{"id":"i","titulo":"T","tipo":"texto","obrigatoria":true}]`), "itens[1].id", "repetido"},
		{"id de opção repetido", doc("t", item(`"tipo":"escolha","opcoes":[{"id":"a","rotulo":"A"},{"id":"a","rotulo":"B"}]`)), "itens[0].opcoes[1].id", "repetido"},
		{"tipo inválido", doc("t", item(`"tipo":"radio"`)), "itens[0].tipo", "tipo inválido"},
		{"tipo vazio", doc("t", item(`"tipo":""`)), "itens[0].tipo", "tipo inválido"},
		{"titulo vazio", doc("t", `[{"id":"i","titulo":" ","tipo":"texto","obrigatoria":true}]`), "itens[0].titulo", "vazio"},
		{"rotulo vazio", doc("t", item(`"tipo":"escolha","opcoes":[{"id":"a","rotulo":""},{"id":"b","rotulo":"B"}]`)), "itens[0].opcoes[0].rotulo", "vazio"},
		{"tipo ausente", doc("t", item(`"opcoes":[]`)), "itens[0].tipo", "campo obrigatório"},
		{"escolha sem opções", doc("t", item(`"tipo":"escolha"`)), "itens[0].opcoes", "campo obrigatório"},
		{"escolha com 1 opção", doc("t", item(`"tipo":"escolha","opcoes":`+opts(1))), "itens[0].opcoes", "de 2 a 10"},
		{"multipla com 11 opções", doc("t", item(`"tipo":"multipla","opcoes":`+opts(11))), "itens[0].opcoes", "de 2 a 10"},
		{"texto com opções", doc("t", item(`"tipo":"texto","opcoes":`+opts(2))), "itens[0].opcoes", "não é permitido"},
		{"ok_ajustar_rejeitar com opções", doc("t", item(`"tipo":"ok_ajustar_rejeitar","opcoes":`+opts(2))), "itens[0].opcoes", "não é permitido"},
		{"obrigatoria ausente", doc("t", `[{"id":"i","titulo":"T","tipo":"texto"}]`), "itens[0].obrigatoria", "campo obrigatório"},
		{"obrigatoria não booleana", doc("t", `[{"id":"i","titulo":"T","tipo":"texto","obrigatoria":"sim"}]`), "itens[0].obrigatoria", "verdadeiro ou falso"},
		{"id fora do padrão", doc("t", `[{"id":"Maiúscula","titulo":"T","tipo":"texto","obrigatoria":true}]`), "itens[0].id", "[a-z0-9_-]"},
		{"id com 41 caracteres", doc("t", `[{"id":"`+long(41)+`","titulo":"T","tipo":"texto","obrigatoria":true}]`), "itens[0].id", "[a-z0-9_-]"},
		{"zero itens", doc("t", `[]`), "itens", "de 1 a 50"},
		{"51 itens", doc("t", "["+strings.TrimSuffix(strings.Repeat(`{"id":"i","titulo":"T","tipo":"texto","obrigatoria":true},`, 51), ",")+"]"), "itens", "de 1 a 50"},
		{"titulo longo", doc("t", `[{"id":"i","titulo":"`+long(201)+`","tipo":"texto","obrigatoria":true}]`), "itens[0].titulo", "200"},
		{"contexto longo", doc("t", item(`"tipo":"texto","contexto":"`+long(2001)+`"`)), "itens[0].contexto", "2000"},
		{"recomendacao longa", doc("t", item(`"tipo":"texto","recomendacao":"`+long(2001)+`"`)), "itens[0].recomendacao", "2000"},
		{"descricao longa", doc("t", item(`"tipo":"escolha","opcoes":[{"id":"a","rotulo":"A","descricao":"`+long(2001)+`"},{"id":"b","rotulo":"B"}]`)), "itens[0].opcoes[0].descricao", "2000"},
		{"rotulo ausente", doc("t", item(`"tipo":"escolha","opcoes":[{"id":"a"},{"id":"b","rotulo":"B"}]`)), "itens[0].opcoes[0].rotulo", "campo obrigatório"},
		{"rotulo longo", doc("t", item(`"tipo":"escolha","opcoes":[{"id":"a","rotulo":"`+long(201)+`"},{"id":"b","rotulo":"B"}]`)), "itens[0].opcoes[0].rotulo", "200"},
		{"tema longo", doc(long(81), baseItens), "tema", "80"},
		{"tema vazio", doc("", baseItens), "tema", "vazio"},
		{"tema sem slug", doc("../!!", baseItens), "tema", "nome de arquivo"},
		{"lixo depois do valor", doc("t", baseItens) + " {}", "(arquivo)", "depois do valor"},
		{"JSON inválido", `{`, "(arquivo)", "JSON inválido"},
		{"raiz não objeto", `[]`, "(raiz)", "objeto"},
		{"acima de 1 MiB", doc(long(MaxBytes), baseItens), "(arquivo)", "1 MiB"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if vs := ValidarPerguntas([]byte(c.in)); !has(vs, c.path, c.msg) {
				t.Errorf("want %s: %s, got %v", c.path, c.msg, vs)
			}
		})
	}
}

func TestValidarPerguntasOK(t *testing.T) {
	in := `{"versao":1,"tema":"Ação — árvore","contexto":"c","itens":` + baseItens + `}`
	if vs := ValidarPerguntas([]byte(in)); len(vs) != 0 {
		t.Fatalf("violations: %v", vs)
	}
	// limits count runes, not bytes: 200 two-byte runes are fine
	titulo := strings.Repeat("é", 200)
	if vs := ValidarPerguntas([]byte(doc("t", `[{"id":"i","titulo":"`+titulo+`","tipo":"texto","obrigatoria":true}]`))); len(vs) != 0 {
		t.Errorf("rune limit: %v", vs)
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{"Banco de dados": "banco-de-dados", "  A/B..c ": "a-b-c", "../../etc": "etc", "ação 2": "a-o-2", ".x": "x"} {
		if got, err := Slug(in); err != nil || got != want {
			t.Errorf("Slug(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "///", "..", "çã"} {
		if got, err := Slug(in); err == nil {
			t.Errorf("Slug(%q) = %q, want error", in, got)
		}
	}
}

func resp(itens string) string {
	return `{"versao":1,"tema":"t","respondido_em":"2026-12-16T10:00:00-03:00","itens":` + itens + `}`
}

func TestValidarRespostas(t *testing.T) {
	p, vs := ParsePerguntas([]byte(doc("t", baseItens)))
	if len(vs) != 0 {
		t.Fatal(vs)
	}
	okDB := `{"id":"db","decisao":"escolhida","opcao_id":"a"}`
	cases := []struct{ name, in, path, msg string }{
		{"item inexistente", resp(`[` + okDB + `,{"id":"zz","decisao":"ok"}]`), "itens[1].id", "item inexistente"},
		{"item repetido", resp(`[` + okDB + `,` + okDB + `]`), "itens[1].id", "mais de uma vez"},
		{"obrigatório sem resposta", resp(`[{"id":"pl","decisao":"ok"}]`), "itens", `"db"`},
		{"opção inexistente", resp(`[{"id":"db","decisao":"escolhida","opcao_id":"q"}]`), "itens[0].opcao_id", "não tem a opção"},
		{"escolha sem opcao_id", resp(`[{"id":"db","decisao":"escolhida"}]`), "itens[0].opcao_id", "campo obrigatório"},
		{"escolha com opcao_ids", resp(`[{"id":"db","decisao":"escolhida","opcao_id":"a","opcao_ids":["a"]}]`), "itens[0].opcao_ids", "só vale em multipla"},
		{"multipla com opcao_id", resp(`[` + okDB + `,{"id":"mu","decisao":"escolhida","opcao_id":"x","opcao_ids":["x"]}]`), "itens[1].opcao_id", "só vale em escolha"},
		{"multipla vazia", resp(`[` + okDB + `,{"id":"mu","decisao":"escolhida","opcao_ids":[]}]`), "itens[1].opcao_ids", "de 1 a 3"},
		{"multipla repetida", resp(`[` + okDB + `,{"id":"mu","decisao":"escolhida","opcao_ids":["x","x"]}]`), "itens[1].opcao_ids[1]", "repetida"},
		{"multipla opção inexistente", resp(`[` + okDB + `,{"id":"mu","decisao":"escolhida","opcao_ids":["w"]}]`), "itens[1].opcao_ids[0]", "não tem a opção"},
		{"ajustar sem texto", resp(`[` + okDB + `,{"id":"pl","decisao":"ajustar"}]`), "itens[1].texto", "preenchido"},
		{"ajustar com texto em branco", resp(`[` + okDB + `,{"id":"pl","decisao":"ajustar","texto":"  "}]`), "itens[1].texto", "preenchido"},
		{"texto sem texto", resp(`[` + okDB + `,{"id":"tx","decisao":"texto"}]`), "itens[1].texto", "preenchido"},
		{"texto com ok", resp(`[` + okDB + `,{"id":"pl","decisao":"ok","texto":"x"}]`), "itens[1].texto", "só vale com"},
		{"texto longo", resp(`[` + okDB + `,{"id":"tx","decisao":"texto","texto":"` + strings.Repeat("a", 10001) + `"}]`), "itens[1].texto", "10000"},
		{"pulada em obrigatório", resp(`[{"id":"db","decisao":"pulada"}]`), "itens[0].decisao", "não vale"},
		{"decisão de outro tipo", resp(`[` + okDB + `,{"id":"tx","decisao":"ok"}]`), "itens[1].decisao", "não vale"},
		{"pulada com texto", resp(`[` + okDB + `,{"id":"pl","decisao":"pulada","texto":"x"}]`), "itens[1].texto", "só vale com"},
		{"campo desconhecido", resp(`[` + okDB + `,{"id":"pl","decisao":"ok","x":1}]`), "itens[1].x", "campo desconhecido"},
		{"versao 2", strings.Replace(resp(`[`+okDB+`]`), `"versao":1`, `"versao":2`, 1), "versao", "versão 1"},
		{"tema diferente", strings.Replace(resp(`[`+okDB+`]`), `"tema":"t"`, `"tema":"u"`, 1), "tema", "igual ao das perguntas"},
		{"data sem fuso", strings.Replace(resp(`[`+okDB+`]`), "-03:00", "", 1), "respondido_em", "RFC 3339"},
		{"data ausente", `{"versao":1,"tema":"t","itens":[` + okDB + `]}`, "respondido_em", "campo obrigatório"},
		{"lixo depois do valor", resp(`[`+okDB+`]`) + "x", "(arquivo)", "depois do valor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if vs := ValidarRespostas(p, []byte(c.in)); !has(vs, c.path, c.msg) {
				t.Errorf("want %s: %s, got %v", c.path, c.msg, vs)
			}
		})
	}
}

func TestValidarRespostasOK(t *testing.T) {
	p, _ := ParsePerguntas([]byte(doc("t", baseItens)))
	for _, in := range []string{
		resp(`[{"id":"db","decisao":"escolhida","opcao_id":"b"}]`), // optional items may be missing
		resp(`[{"id":"db","decisao":"escolhida","opcao_id":"a"},{"id":"mu","decisao":"escolhida","opcao_ids":["x","z"]},{"id":"pl","decisao":"rejeitar"},{"id":"tx","decisao":"pulada"}]`),
		resp(`[{"id":"db","decisao":"escolhida","opcao_id":"a"},{"id":"pl","decisao":"ajustar","texto":"mude"},{"id":"tx","decisao":"texto","texto":"oi"}]`),
		strings.Replace(resp(`[{"id":"db","decisao":"escolhida","opcao_id":"a"}]`), "-03:00", "Z", 1),
	} {
		if vs := ValidarRespostas(p, []byte(in)); len(vs) != 0 {
			t.Errorf("%s: %v", in, vs)
		}
	}
}
