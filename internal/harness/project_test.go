package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProject(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "project.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// conventions.code_language no longer exists (ADR-011, amendment of 2026-12-05): any value under the top-level `conventions` is only flagged as legacy.
func TestLegacyCodeLanguageIsDetectedUnderConventionsWhateverTheValue(t *testing.T) {
	for _, v := range []string{"en", "pt-br", `"en"`, "xx", `""`, "", "en # inglês"} {
		got, err := ReadProjectCheck(writeProject(t, "profile: none\nconventions:\n  code_language: "+v+"\nnotes: []\n"))
		if err != nil || !got.LegacyCodeLanguage || got.LegacyLanguage {
			t.Errorf("%q deveria ser só a chave antiga: %+v %v", v, got, err)
		}
	}
}

func TestLegacyCodeLanguageOnlyCountsUnderTopLevelConventions(t *testing.T) {
	for name, body := range map[string]string{
		"sem a chave":               "profile: none\nconventions:\n  other: x\n",
		"outro bloco":               "notes:\n  code_language: xx\n",
		"conventions_applied":       "conventions_applied:\n  code_language: xx\n",
		"comentário":                "conventions:\n  # code_language: xx\n  other: 1\n",
		"conventions como lista":    "conventions:\n  - code_language: xx\n",
		"chave de topo igual":       "code_language: xx\n",
		"depois de outro bloco":     "conventions:\n  other: 1\nnotes:\n  code_language: xx\n",
		"arquivo vazio":             "",
		"só comentário e em branco": "# nada\n\n",
	} {
		got, err := ReadProjectCheck(writeProject(t, body))
		if err != nil || got.LegacyCodeLanguage {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
}

func TestProjectLegacyLanguageIsDetected(t *testing.T) {
	for _, line := range []string{"language: en", "language: pt-br", "language: fr", "language:"} {
		got, err := ReadProjectCheck(writeProject(t, "# exemplo\n"+line+"\nprofile: none\n"))
		if err != nil || !got.LegacyLanguage || got.LegacyCodeLanguage {
			t.Errorf("%q: %+v %v", line, got, err)
		}
	}
	for _, body := range []string{"# language: en\nprofile: none\n", "notes:\n  language: en\n", "languages: x\n", "profile: none\n"} {
		if got, _ := ReadProjectCheck(writeProject(t, body)); got.LegacyLanguage {
			t.Errorf("%q não é a opção antiga", body)
		}
	}
}

func TestReadProjectCheckAbsentAndInvalidFiles(t *testing.T) {
	if got, err := ReadProjectCheck(filepath.Join(t.TempDir(), "nao-existe.yaml")); err != nil || got != (ProjectCheck{}) {
		t.Errorf("ausente: %+v %v", got, err)
	}
	if _, err := ReadProjectCheck(t.TempDir()); err == nil {
		t.Error("um diretório no lugar do arquivo deveria dar erro")
	}
	big := writeProject(t, strings.Repeat("a: 1\n", maxConfigBytes/5+10))
	if _, err := ReadProjectCheck(big); err == nil {
		t.Error("arquivo acima do limite deveria dar erro")
	}
	// CRLF (arquivo vindo do Windows)
	if got, err := ReadProjectCheck(writeProject(t, "language: en\r\nconventions:\r\n  code_language: pt-br\r\n")); err != nil || !got.LegacyLanguage || !got.LegacyCodeLanguage {
		t.Errorf("crlf: %+v %v", got, err)
	}
}
