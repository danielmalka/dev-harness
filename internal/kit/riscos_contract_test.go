package kit

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Card 313 contract: /dh:setup may add a `Riscos do projeto:` line to the project instructions. It rides on the
// same owner's yes as the `Fatos do sistema:` line, never asks a second question, and its text is fixed, so this
// test pins the two lines and the consent rule in the command and in the skill that must agree.
const (
	riscosRepoLine   = "Riscos do projeto: antes de planejar, decidir arquitetura, corrigir área sensível ou desempatar regras, consulte .harness/RISKS.md (incidentes e prevenção) e .harness/FACTS.md (só confirmado; o código vence)."
	riscosGlobalLine = `Riscos do projeto: antes de planejar, decidir arquitetura, corrigir área sensível ou desempatar regras, consulte RISKS.md (incidentes e prevenção) e FACTS.md (só confirmado; o código vence) no harness dir (caminho em "dh harness-path --json", campo dir).`
)

// section returns the text from the first line that starts with head up to the next line that starts with stop, so a
// phrase the "Como provar" section also uses counts only when the risks section itself says it.
func section(t *testing.T, file, head, stop string) string {
	t.Helper()
	text := lerDoRepo(t, file)
	i := strings.Index(text, head)
	if i < 0 {
		t.Fatalf("%s must have the section %q", file, head)
	}
	rest := text[i+len(head):]
	if j := strings.Index(rest, stop); j >= 0 {
		rest = rest[:j]
	}
	return head + rest
}

func sectionMustContain(t *testing.T, file, sec string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(sec, want) {
			t.Errorf("%s, risks section, must say %q", file, want)
		}
	}
}

func TestSetupRiscosLineContract(t *testing.T) {
	setup := ".commands/setup.md"
	onboarding := ".skills/project-onboarding/SKILL.md"

	// the frontmatter and the facts paragraph hand the same yes on to the risks line
	mustContain(t, setup,
		"a linha `Como provar cada parte:` e a linha `Riscos do projeto:` no mesmo arquivo, pelo mesmo mecanismo e com o mesmo sim",
		"O mesmo sim cobre a linha `Como provar cada parte:` e a linha `Riscos do projeto:` das seções seguintes; não faça uma segunda pergunta.",
	)
	// the closed lists of what setup may write into the project's own instruction file name the risks line too
	mustContain(t, setup,
		"nunca modifique os arquivos de instruções do próprio projeto, exceto para acrescentar a linha `Fatos do sistema:`, a linha `Como provar cada parte:` e a linha `Riscos do projeto:`, com o sim do dono",
	)
	mustContain(t, onboarding,
		"As únicas exceções são a linha de referência do `FACTS.md`, a linha `Como provar cada parte:` e a linha `Riscos do projeto:`, só com o sim do dono",
		"\"Linha de referência dos riscos\")",
		"exceto a linha de referência do `FACTS.md`, a linha `Como provar cada parte:` e a linha `Riscos do projeto:` que o dono aceitou",
	)
	mustContain(t, onboarding,
		"O mesmo sim cobre também a linha `Como provar cada parte:` e a linha `Riscos do projeto:` das seções seguintes; não faça uma segunda pergunta.",
	)

	sec := section(t, setup, "Linha de referência dos riscos", "\n\n")
	sectionMustContain(t, setup, sec,
		"com o mesmo sim dado à linha do `Fatos do sistema:`",
		"`"+riscosRepoLine+"` no modo `repo`",
		"`"+riscosGlobalLine+"`",
		"Se o dono recusou a linha do `Fatos do sistema:`, não acrescente esta; não faça uma segunda pergunta.",
		"Quando o arquivo já tem uma linha que começa com `Riscos do projeto:`, não acrescente outra.",
		"Nunca use `@import` para o `RISKS.md`",
	)

	sec = section(t, onboarding, "## Linha de referência dos riscos", "\n## ")
	sectionMustContain(t, onboarding, sec,
		"A linha usa o mesmo sim da linha do `Fatos do sistema:`; se o dono recusou aquela, esta também não é escrita, e não há uma segunda pergunta.",
		"```\n"+riscosRepoLine+"\n```",
		"```\n"+riscosGlobalLine+"\n```",
		"quando o arquivo já tem uma linha que começa com `Riscos do projeto:`, não acrescente outra",
		"Nunca use `@import` para o `RISKS.md` nem para o `FACTS.md`.",
	)

	// the fixed text appears once per mode in each file, so a second, drifting copy fails too
	for _, f := range []string{setup, onboarding} {
		text := lerDoRepo(t, f)
		for _, line := range []string{riscosRepoLine, riscosGlobalLine} {
			if n := strings.Count(text, line); n != 1 {
				t.Errorf("%s must state the line exactly once, found %d: %q", f, n, line)
			}
		}
	}
}

// FIX-203: the JSON of harness-path carries the harness dir in `dir`; no current text may name another field.
// docs/adr, docs/prd and CHANGELOG are history.
func TestHarnessPathFieldIsDir(t *testing.T) {
	wrong := regexp.MustCompile("campo `?harness")
	root := filepath.Join("..", "..")
	for _, top := range []string{"AGENTS.md", "README.md", ".commands", ".skills", ".agents", "templates", "profiles", "adapters", "docs", "cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if rel := filepath.ToSlash(path); strings.HasSuffix(rel, "docs/adr") || strings.HasSuffix(rel, "docs/prd") {
					return filepath.SkipDir
				}
				return nil
			}
			b, err := os.ReadFile(path)
			if err == nil && wrong.Match(b) {
				t.Errorf("%s says the harness field; the field of dh harness-path --json is dir", path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
