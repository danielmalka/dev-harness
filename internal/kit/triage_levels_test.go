package kit

import (
	"path/filepath"
	"regexp"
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

// Card 440 pilot (2026-12-12): the coordinator ran plain `dh harness-path`, read "mode: none", skipped TRIAGE.md and never opened with "Triagem:".
// `metrics` is filled even in mode none (cmd/dh TestHarnessPathMetricsField), so the prose must say so and put the Triagem line first.
func TestCoordinatorOpensWithTheTriageLine(t *testing.T) {
	text := lerDoRepo(t, ".agents/coordinator.md")
	_, reception, ok := strings.Cut(text, "## Recepção\n")
	if !ok {
		t.Fatal(".agents/coordinator.md lost its Recepção section")
	}
	first, _, _ := strings.Cut(reception, "\n")
	for _, want := range []string{"Triagem: <NÍVEL>", "skill `triage`", "carrega antes de classificar"} {
		if !strings.Contains(first, want) {
			t.Errorf("first Recepção rule must name %q, got: %s", want, first)
		}
	}
}

func TestTriageRecordDoesNotDependOnTheHarnessMode(t *testing.T) {
	for _, f := range []string{".agents/coordinator.md", ".skills/triage/SKILL.md"} {
		text := lerDoRepo(t, f)
		for _, want := range []string{"dh harness-path --json", "`none`", "`metrics`"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s must say that TRIAGE.md comes from `metrics` of `dh harness-path --json`, also in mode none (missing %s)", f, want)
			}
		}
	}
	skill := lerDoRepo(t, ".skills/triage/SKILL.md")
	if !strings.Contains(skill, "não é motivo para pular o registro") {
		t.Error("the triage skill must state that mode none is not a reason to skip TRIAGE.md")
	}
}

// Card 440 pilot 3 (2026-12-12): the coordinator wrote "não" as the rise and "—" or the diff sha as the brief hash, and the runner read both as failures.
// The runner (evals/ab-impact/scripts, triage_columns_test.go) reads these two columns, so the skill must name the values it expects.
func TestTriageSkillNamesTheValuesOfTheRiseAndHashColumns(t *testing.T) {
	skill := lerDoRepo(t, ".skills/triage/SKILL.md")
	for _, want := range []string{"**Subida pós-diff**: `—` quando o nível não subiu", "Grave o sha do MANIFEST na coluna \"hash do brief\"", "64 caracteres hexadecimais minúsculos", "o hash do brief é o `sha256` do texto exato enviado"} {
		if !strings.Contains(skill, want) {
			t.Errorf(".skills/triage/SKILL.md must keep %q: the A/B runner reads the rise and hash columns", want)
		}
	}
}

// Card 440, pilot-4 adjustments: the short path of the simple level (fewer coordinator turns) and the "Triagem:" line repeated
// as the first line of the final report. The diff in step 2 comes from `dh triagem depois` (it closes the pack) and the counts run against the base of step 1 (ADR-021).
func TestSimpleShortPathAndFinalReportLineStayInTheProse(t *testing.T) {
	skill := lerDoRepo(t, ".skills/triage/SKILL.md")
	_, rest, ok := strings.Cut(skill, "## Caminho curto do simples\n")
	if !ok {
		t.Fatal(".skills/triage/SKILL.md lost its Caminho curto do simples section")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"dh triagem antes", "dh triagem depois <dir>", "dh triagem fim <dir>", "`<base>`", "git rev-parse --short HEAD", "dh pacote-cego fechar <dir>", "git diff --numstat <base>"} {
		if !strings.Contains(section, want) {
			t.Errorf("the short path must name %q (3 calls of dh triagem, and the loose commands as the fallback; a diff without the base misses the builder's commits and new files)", want)
		}
	}
	if got := regexp.MustCompile(`(?m)^[0-9]+\. `).FindAllString(section, -1); len(got) != 3 {
		t.Errorf("the short path has exactly 3 numbered calls, got %d (PRD-037 C)", len(got))
	}
	if strings.Contains(skill, "`Bash`") {
		t.Error("the triage skill is copied to every tool: say \"comando de shell\", not the Claude Code tool name `Bash`")
	}
	for _, want := range []string{"A linha sai **duas vezes**", "primeira linha do relatório final"} {
		if !strings.Contains(skill, want) {
			t.Errorf("the triage skill must say that the Triagem line also opens the final report: missing %q", want)
		}
	}
	coordinator := lerDoRepo(t, ".agents/coordinator.md")
	if !strings.Contains(coordinator, "primeira linha do relatório final") {
		t.Error("the coordinator must repeat the Triagem line as the first line of the final report")
	}
}
