package decidir

import (
	"fmt"
	"os"
	"path/filepath"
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
	if err := os.MkdirAll(dir, 0o755); err != nil {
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
