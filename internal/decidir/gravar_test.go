package decidir

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var dia = time.Date(2026, 12, 17, 23, 30, 0, 0, time.Local)

func TestGravarNomeEConteudo(t *testing.T) {
	raiz := t.TempDir()
	got, err := Gravar(raiz, "Banco de Dados!", dia, []byte("{}\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(raiz, "docs", "decisoes", "2026-12-17-banco-de-dados.json")
	if got != want {
		t.Fatalf("caminho = %s, quer %s", got, want)
	}
	if b, _ := os.ReadFile(got); string(b) != "{}\n" {
		t.Errorf("conteúdo = %q", b)
	}
}

func TestGravarNaoSobrescreve(t *testing.T) {
	raiz := t.TempDir()
	var nomes []string
	for i := 0; i < 3; i++ {
		p, err := Gravar(raiz, "x", dia, []byte{byte('a' + i)})
		if err != nil {
			t.Fatal(err)
		}
		nomes = append(nomes, filepath.Base(p))
	}
	if strings.Join(nomes, ",") != "2026-12-17-x.json,2026-12-17-x-2.json,2026-12-17-x-3.json" {
		t.Errorf("nomes = %v", nomes)
	}
	if b, _ := os.ReadFile(filepath.Join(raiz, "docs", "decisoes", "2026-12-17-x.json")); string(b) != "a" {
		t.Errorf("o primeiro foi sobrescrito: %q", b)
	}
}

func TestGravarConcorrente(t *testing.T) {
	raiz := t.TempDir()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := Gravar(raiz, "x", dia, []byte("{}")); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if es, _ := os.ReadDir(filepath.Join(raiz, "docs", "decisoes")); len(es) != 8 {
		t.Errorf("%d arquivos, quer 8", len(es))
	}
}

func TestGravarTemaHostilNaoEscapa(t *testing.T) {
	for _, tema := range []string{"../x", "../../etc/passwd", "a/b", ".oculto", "..", `..\x`} {
		raiz := t.TempDir()
		p, err := Gravar(raiz, tema, dia, []byte("{}"))
		if tema == ".." {
			if err == nil {
				t.Errorf("%q: tema sem letras devia falhar", tema)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", tema, err)
			continue
		}
		dir := filepath.Join(raiz, "docs", "decisoes")
		if filepath.Dir(p) != dir || strings.HasPrefix(filepath.Base(p), ".") {
			t.Errorf("%q gravou em %s", tema, p)
		}
	}
	if _, err := Gravar(t.TempDir(), "---", dia, nil); err == nil {
		t.Error("slug vazio devia falhar")
	}
}

func TestGravarFalhaDeEscritaNaoDeixaArquivo(t *testing.T) {
	old := escreverCopia
	escreverCopia = func(f *os.File, b []byte) error { f.Write(b[:1]); return os.ErrInvalid }
	defer func() { escreverCopia = old }()
	raiz := t.TempDir()
	if _, err := Gravar(raiz, "x", dia, []byte("{}")); err == nil {
		t.Fatal("devia falhar")
	}
	if es, _ := os.ReadDir(filepath.Join(raiz, "docs", "decisoes")); len(es) != 0 {
		t.Errorf("sobrou arquivo parcial: %v", es)
	}
}

func TestGravarRecusaSymlinkParaForaDaRaiz(t *testing.T) {
	for _, alvo := range []string{"decisoes", "docs"} {
		raiz, fora := t.TempDir(), t.TempDir()
		var link string
		if alvo == "docs" {
			link = filepath.Join(raiz, "docs")
		} else {
			os.MkdirAll(filepath.Join(raiz, "docs"), 0o755)
			link = filepath.Join(raiz, "docs", "decisoes")
		}
		if err := os.Symlink(fora, link); err != nil {
			t.Skipf("symlink indisponível: %v", err)
		}
		if _, err := Gravar(raiz, "x", dia, []byte("{}")); err == nil {
			t.Errorf("%s: devia recusar", alvo)
		}
		if alvo == "docs" {
			if _, err := os.Stat(filepath.Join(fora, "decisoes")); err == nil {
				t.Error("criou a pasta fora da raiz")
			}
		} else if es, _ := os.ReadDir(fora); len(es) != 0 {
			t.Errorf("gravou fora: %v", es)
		}
	}
}

func TestGravarAceitaSymlinkParaDentroDaRaiz(t *testing.T) {
	raiz := t.TempDir()
	os.MkdirAll(filepath.Join(raiz, "real"), 0o755)
	if err := os.Symlink(filepath.Join(raiz, "real"), filepath.Join(raiz, "docs")); err != nil {
		t.Skipf("symlink indisponível: %v", err)
	}
	if _, err := Gravar(raiz, "x", dia, []byte("{}")); err != nil {
		t.Error(err)
	}
}
