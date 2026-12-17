package kit

import (
	"strings"
	"testing"
)

// PRD-038 task CK (ticket TCK): the form offer in requirements-discovery and /dh:discover.
var decidirProseFiles = []string{".skills/requirements-discovery/SKILL.md", ".commands/discover.md"}

// R30: only the Coordinator, in the main session, runs the form; product-discovery returns the decisions.
func TestDecidirOfferCoordinatorRunsItProductDiscoveryDoesNot(t *testing.T) {
	nega := []string{"nunca roda o formulário", "não roda o formulário"}
	for i, f := range decidirProseFiles {
		needAll(t, f, lerDoRepo(t, f), "na sessão principal", "`perguntas.json`", "`dh decidir --validar", "`product-discovery`", "devolve as decisões", nega[i])
	}
}

// R31: one boundary of independent questions; a dependent question waits for the next round.
func TestDecidirOfferCarriesOnlyTheBoundary(t *testing.T) {
	needAll(t, decidirProseFiles[0], lerDoRepo(t, decidirProseFiles[0]), "fronteira", "pergunta que depende de outra espera a rodada seguinte")
	needAll(t, decidirProseFiles[1], lerDoRepo(t, decidirProseFiles[1]), "fronteira", "3 perguntas independentes")
}

// R32: threshold of 3, one-line offer, numbered prose stays the default and the fallback.
func TestDecidirOfferThresholdOneLineAndProseFallback(t *testing.T) {
	skill, cmd := lerDoRepo(t, decidirProseFiles[0]), lerDoRepo(t, decidirProseFiles[1])
	needAll(t, decidirProseFiles[0], skill, "pelo menos 3 perguntas independentes", "numa linha", "a prosa numerada continua o padrão", "recusar ou não responder", "voltam à prosa numerada")
	needAll(t, decidirProseFiles[1], cmd, "pelo menos 3 perguntas independentes", "numa linha", "a prosa numerada continua o padrão", "recusar ou não responder")
}

// R33: the shell timeout warning, in terms that hold for any CLI.
func TestDecidirOfferWarnsAboutShellTimeout(t *testing.T) {
	for _, f := range decidirProseFiles {
		needAll(t, f, lerDoRepo(t, f), "tempo limite do shell", "segundo plano")
	}
}

// Exit codes the prose cites must match cmd/dh/decidir.go (0, 2 cancelled, 3 --espera expired).
func TestDecidirOfferExitCodesMatchTheCommand(t *testing.T) {
	needAll(t, decidirProseFiles[0], lerDoRepo(t, decidirProseFiles[0]), "Saída 0 traz o `respostas.json` no stdout", "2 (cancelou)", "3 (`--espera` esgotada)")
	needAll(t, "cmd/dh/decidir.go", lerDoRepo(t, "cmd/dh/decidir.go"), "decidirEnviou   = 0", "decidirCancelou = 2", "decidirEsgotou  = 3")
}

// R33/R34: no adapter-only tool name in the kit prose.
func TestDecidirOfferNamesNoAdapterTool(t *testing.T) {
	for _, f := range decidirProseFiles {
		text := lerDoRepo(t, f)
		for _, banned := range []string{"AskUserQuestion", "run_in_background", "Monitor"} {
			if strings.Contains(text, banned) {
				t.Errorf("%s must not name the adapter-only tool %q", f, banned)
			}
		}
	}
}

// Criterion 5: the tutorial section carries the offer, who runs it and the timeout warning.
func TestTutorialDecidirSectionHasOfferRunnerAndTimeoutWarning(t *testing.T) {
	_, section, ok := strings.Cut(lerDoRepo(t, "docs/tutorial.html"), "Decidir num formulário")
	if !ok {
		t.Fatal("docs/tutorial.html lost the section \"Decidir num formulário\"")
	}
	needAll(t, "docs/tutorial.html (Decidir num formulário)", section, "pelo menos 3 perguntas independentes", "em uma linha", "na sessão principal", "não roda o formulário", "tempo limite do shell")
}
