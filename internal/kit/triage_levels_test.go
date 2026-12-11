package kit

import (
	"path/filepath"
	"strings"
	"testing"
)

// The four sections of the blind brief (ADR-020): the skill writes them, the qa-verifier reads them and the mod (triage.ts, validateBlindBrief) checks them.
var blindBriefSections = []string{"## Pedido original", "## Critério de aceite", "## Base", "## Diff"}

func TestFlowByLevelReplacesTheLeanFlow(t *testing.T) {
	for _, root := range []string{".agents", ".skills", ".commands"} {
		for _, path := range iterTextFiles(filepath.Join("..", "..", root)) {
			text, err := readText(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, old := range []string{"fluxo enxuto", "Fluxo enxuto", "tarefa pequena", "Tarefa pequena"} {
				if strings.Contains(text, old) {
					t.Errorf("%s still names the removed lean flow (%q): since ADR-020 the level is simples, see the triage skill", path, old)
				}
			}
		}
	}
}

func TestCoordinatorStaysWithinItsLineCeiling(t *testing.T) {
	const ceiling = 165 // PRD 440: the long rule and the brief template live in the triage skill, loaded on demand
	text := lerDoRepo(t, ".agents/coordinator.md")
	if lines := strings.Count(text, "\n") + 1; lines > ceiling {
		t.Errorf(".agents/coordinator.md has %d lines, over the ceiling of %d: move text to .skills/triage/SKILL.md", lines, ceiling)
	}
}

func TestBlindBriefSectionsAreSharedByTheSkillAndTheVerifier(t *testing.T) {
	for _, f := range []string{".skills/triage/SKILL.md", ".agents/qa-verifier.md"} {
		text := lerDoRepo(t, f)
		for _, section := range blindBriefSections {
			if !strings.Contains(text, section) {
				t.Errorf("%s must name the blind brief section %q", f, section)
			}
		}
	}
}
