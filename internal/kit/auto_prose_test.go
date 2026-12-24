package kit

import (
	"strings"
	"testing"
)

const (
	autoCmd   = ".commands/auto.md"
	buildCmd  = ".commands/build.md"
	resumeCmd = ".commands/resume.md"
)

func refuse(t *testing.T, file, text string, banned ...string) {
	t.Helper()
	for _, b := range banned {
		if strings.Contains(text, b) {
			t.Errorf("%s must not say %q", file, b)
		}
	}
}

// PRD-044 R2-R4, R15: the second document validation does not stop /dh:auto; a product contradiction does.
func TestAutoFollowsAfterTheSecondDocumentValidation(t *testing.T) {
	needIn(t, autoCmd, "## Roteamento",
		"contradição de produto (a correção de um achado exige mudar ou contrariar uma decisão do dono)",
		"a segunda validação de documento", "`changes required`", "não despache uma terceira validação",
		"`<documento>.review.md`", "siga para a etapa seguinte")
	needIn(t, autoCmd, "## Limites", "salvo a exceção da segunda validação de documento")
	refuse(t, autoCmd, lerDoRepo(t, autoCmd), "duas rodadas para a validação de documento")
	for _, f := range []string{".skills/document-review/SKILL.md", ".agents/coordinator.md", "AGENTS.md"} {
		needAll(t, f, lerDoRepo(t, f), "`/dh:auto`", "segunda validação", "contradição de produto")
	}
}

// PRD-044 R20: the questionnaire modes decide how discovery interviews.
func TestAutoModesDriveTheInterview(t *testing.T) {
	needIn(t, autoCmd, "## Roteamento",
		"No modo (a), a descoberta adota a recomendação de cada pergunta e a registra",
		"Nos modos (b) e (c), ela pergunta em rodadas", "todas as perguntas que já podem ser respondidas", "numeradas")
}

// PRD-044 R5, R6, R17-R19: one branch, worktree and pull request per group.
func TestAutoOpensOnePullRequestPerGroup(t *testing.T) {
	needIn(t, autoCmd, "## Roteamento",
		"funciona sozinho sobre a `main`", "formam um grupo só", "não cria dependência",
		"antes do `build`", "`<base-branch>-g<k>`", "`.worktrees/AUTO-<n>-g<k>`", "`g<k> <unidade>`",
		"`/dh:review` uma vez por grupo", "autorizações (3) a (6)", "todas a partir da `main`")
	needIn(t, autoCmd, "## Limites", "nenhum branch por fatia")
	refuse(t, autoCmd, lerDoRepo(t, autoCmd), "`Stage: merge`", "`Stage: release`", "`Stage: cleanup`", "Nenhum branch além do único", "nenhum branch além do único", "lote inteiro", "único commit", "único pull request")
	needIn(t, ".skills/implementation-planning/SKILL.md", "## Procedimento", "## Grupos", "funciona sozinho sobre a `main`")
	needIn(t, buildCmd, "## Worktree", "`AUTO-<n>-g<k>`", "`<base-branch>-g<k>`", "no fim de cada grupo")
	refuse(t, buildCmd, lerDoRepo(t, buildCmd), "o branch é o único")
	needIn(t, resumeCmd, "## Roteamento", "`Stage: g<k> <unidade>`", "`.worktrees/AUTO-<n>-g<k>`", "`<base-branch>-g<k>`")
}
