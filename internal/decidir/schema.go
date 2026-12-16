// Package decidir holds the schema v1 of `dh decidir` (PRD-038): the questions file the agent writes and
// the answers file the owner returns, plus their validation.
package decidir

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Versao is the only schema version this dh reads.
const Versao = 1

// MaxBytes is the largest input file accepted.
const MaxBytes = 1 << 20

// Item types.
const (
	TipoEscolha  = "escolha"
	TipoMultipla = "multipla"
	TipoOAR      = "ok_ajustar_rejeitar"
	TipoTexto    = "texto"
)

// Answer decisions.
const (
	DecisaoOK        = "ok"
	DecisaoAjustar   = "ajustar"
	DecisaoRejeitar  = "rejeitar"
	DecisaoEscolhida = "escolhida"
	DecisaoTexto     = "texto"
	DecisaoPulada    = "pulada"
)

// Limits (PRD-038 R11, R13, R15), counted in runes.
const (
	maxTema      = 80
	maxTitulo    = 200
	maxRotulo    = 200
	maxLongo     = 2000
	maxTextoResp = 10000
	maxItens     = 50
	minOpcoes    = 2
	maxOpcoes    = 10
	idMaxRunes   = 40
	campoObrigat = "campo obrigatório"
	tipoObjeto   = "deve ser um objeto"
	tipoTextoMsg = "deve ser um texto"
	tipoListaMsg = "deve ser uma lista"
	tipoBoolMsg  = "deve ser verdadeiro ou falso"
	tipoNaoVazio = "não pode ser vazio"
)

var idPattern = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

// Perguntas is a validated questions file.
type Perguntas struct {
	Versao   int
	Tema     string
	Contexto string
	Itens    []Item
}

// Item is one question.
type Item struct {
	ID           string
	Titulo       string
	Contexto     string
	Tipo         string
	Opcoes       []Opcao
	Recomendacao string
	Obrigatoria  bool
}

// Opcao is one option of an escolha or multipla item.
type Opcao struct {
	ID        string
	Rotulo    string
	Descricao string
}

// Violacao is one schema problem: Caminho is the field path (`itens[2].opcoes[0].id`).
type Violacao struct {
	Caminho  string
	Mensagem string
}

func (v Violacao) String() string { return v.Caminho + ": " + v.Mensagem }

// Slug derives a file name part from a tema: lowercase [a-z0-9-], no leading or trailing dash, no dot or slash.
func Slug(tema string) (string, error) {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(tema) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.TrimSuffix(b.String(), "-")
	if s == "" {
		return "", errSlugVazio
	}
	return s, nil
}

type slugError string

func (e slugError) Error() string { return string(e) }

const errSlugVazio = slugError("o tema não gera nome de arquivo: use letras ou números")

func runes(s string) int { return utf8.RuneCountInString(s) }
