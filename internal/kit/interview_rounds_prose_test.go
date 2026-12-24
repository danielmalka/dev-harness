package kit

import (
	"strings"
	"testing"
)

// PRD-044 R7-R10, R20: discovery interviews in rounds and only concludes with no open decision.
var interviewFiles = []string{
	".skills/requirements-discovery/SKILL.md",
	".commands/discover.md",
	".agents/product-discovery.md",
	".agents/coordinator.md",
	"cmd/dh/perfis/pm.md",
}

func TestInterviewAsksInRounds(t *testing.T) {
	for _, f := range interviewFiles {
		text := lerDoRepo(t, f)
		needAll(t, f, text, "todas as perguntas que já podem ser respondidas", "numeradas", "cada uma com uma recomendação", "rodada seguinte", "silêncio")
		for _, banned := range []string{"uma pergunta bloqueante por vez", "uma pergunta por vez", "uma por vez"} {
			if strings.Contains(strings.ToLower(text), banned) {
				t.Errorf("%s must not say %q", f, banned)
			}
		}
	}
}

func TestInterviewEndsWithoutOpenDecision(t *testing.T) {
	for _, f := range interviewFiles {
		if f == ".agents/coordinator.md" {
			continue
		}
		needAll(t, f, lerDoRepo(t, f), "decisão aberta", "diamento explícito do dono")
	}
	needIn(t, interviewFiles[0], "## Procedimento", "pesquise os fatos antes de perguntar", "No modo (a) do `/dh:auto`, adote a recomendação e registre-a")
}
