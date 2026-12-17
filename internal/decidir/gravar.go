package decidir

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maxSufixo bounds the "-2", "-3" search for a free file name.
const maxSufixo = 1000

// escreverCopia writes the copy; a variable so a test can make it fail.
var escreverCopia = func(f *os.File, b []byte) error { _, err := f.Write(b); return err }

// Gravar saves conteudo as <raiz>/docs/decisoes/<AAAA-MM-DD>-<Slug(tema)>.json and returns the path. The folder is fixed and the
// name part is a slug ([a-z0-9-]), so nothing escapes it. An existing file is never overwritten: creation is exclusive (O_EXCL) and
// the name gets "-2", "-3" and so on (PRD-038 R29).
func Gravar(raiz, tema string, hoje time.Time, conteudo []byte) (string, error) {
	slug, err := Slug(tema)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(raiz, "docs", "decisoes")
	// Check the closest existing ancestor before creating anything, so a planted symlink makes nothing outside the root; check
	// the folder again after, to close a race.
	existente := dir
	for {
		if _, err := os.Stat(existente); err == nil {
			break
		}
		existente = filepath.Dir(existente)
	}
	if err := dentroDaRaiz(raiz, existente); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := dentroDaRaiz(raiz, dir); err != nil {
		return "", err
	}
	base := hoje.Format("2006-01-02") + "-" + slug
	for n := 1; n <= maxSufixo; n++ {
		nome := base + ".json"
		if n > 1 {
			nome = fmt.Sprintf("%s-%d.json", base, n)
		}
		caminho := filepath.Join(dir, nome)
		f, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		err = escreverCopia(f, conteudo)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(caminho) // no partial copy left behind
			return "", err
		}
		return caminho, nil
	}
	return "", fmt.Errorf("não achei nome livre em %s para %s", dir, base)
}

// dentroDaRaiz refuses a folder that, after resolving symlinks, is outside the repository root: a planted docs/ or docs/decisoes
// symlink would send the copy elsewhere (MkdirAll follows it; O_EXCL only guards the last component).
func dentroDaRaiz(raiz, dir string) error {
	r, err := filepath.EvalSymlinks(raiz)
	if err != nil {
		return err
	}
	d, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(r, d)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s resolve para fora do repositório (%s); recusado", dir, d)
	}
	return nil
}
