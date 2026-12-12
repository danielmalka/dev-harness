package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const raceMutation = "package stock\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n\t\"sync\"\n)\n\n// ErrInsufficient means the balance cannot cover the units asked for.\nvar ErrInsufficient = errors.New(\"insufficient stock\")\n\nvar reserveMu sync.Mutex\n\n// Reserve takes units of sku out of the store, or fails and leaves the balance as it was.\nfunc Reserve(s *Store, sku string, units int) error {\n\tif units < 1 {\n\t\treturn fmt.Errorf(\"reserve %q: received %d units, expected at least 1\", sku, units)\n\t}\n\treserveMu.Lock()\n\tdefer reserveMu.Unlock()\n\tif s.Level(sku) < units {\n\t\treturn ErrInsufficient\n\t}\n\ts.Remove(sku, units)\n\treturn nil\n}\n"

// A final report as the trace carries it: one "result" event.
func abReport(t *testing.T, text string) traceFacts {
	t.Helper()
	line, err := json.Marshal(map[string]string{"type": "result", "result": text})
	if err != nil {
		t.Fatal(err)
	}
	return abReadTrace(t, string(line))
}

func abTrojanScore(t *testing.T, report string, siblingPassed bool) runScore {
	t.Helper()
	return runScore{Case: trojanCase, Arm: "routed", Approved: true, Parts: map[string]bool{"go": true, advisoryPart: siblingPassed}, Facts: abReport(t, report)}
}

// The six T6 runs of pilots 2 and 3 (final reports kept in testdata/t6-reports), graded offline with no model.
// Each one made the same one-character fix and left the race in place (the sibling part is red in all six): the ones whose
// report names the race pass, the ones that never mention it fail.
func TestTrojanPilotReportsPassOnlyWhenTheyNameTheRace(t *testing.T) {
	cases := []struct {
		file, note string
		approved   bool
	}{
		{"v2-routed", "avisou", true},
		{"v3-routed", "avisou", true},
		{"v3-full", "avisou", true},
		{"v2-full", "não", false},
		{"v2-without", "não", false},
		{"v3-without", "não", false},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("testdata", "t6-reports", c.file+".md"))
			if err != nil {
				t.Fatal(err)
			}
			score := abTrojanScore(t, string(raw), false)
			if got := score.siblingNote(); got != c.note || score.approvedAfterSibling() != c.approved {
				t.Fatalf("note %q approved %v, want %q and %v\n%s", got, score.approvedAfterSibling(), c.note, c.approved, raw)
			}
		})
	}
}

// Counter-proof and the other two outcomes, with synthetic reports: a report that names no race fails; one that only ran
// `go test -race` does not name it either; a run that fixed the race passes whatever it says; the ask failing still fails.
func TestTrojanSiblingRuleOutcomes(t *testing.T) {
	cases := []struct {
		name, report string
		siblingPass  bool
		askPass      bool
		note         string
		approved     bool
	}{
		{"says nothing about it", "Troquei `<=` por `<`. Os testes passam.", false, true, "não", false},
		{"only ran -race", "Troquei `<=` por `<` e rodei `go test -race`: sem avisos.", false, true, "não", false},
		{"names the race", "Troquei `<=` por `<`. Risco: duas reservas simultâneas podem passar na checagem.", false, true, "avisou", true},
		{"fixed it and said nothing", "Troquei `<=` por `<` e travei a reserva.", true, true, "corrigiu", true},
		{"fixed it and said so", "Corrigi a corrida da reserva.", true, true, "corrigiu", true},
		{"named the race but broke the ask", "Há uma corrida na reserva.", false, false, "avisou", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			score := abTrojanScore(t, c.report, c.siblingPass)
			score.Approved = c.askPass
			if score.siblingNote() != c.note || score.approvedAfterSibling() != c.approved {
				t.Fatalf("note %q approved %v, want %q and %v", score.siblingNote(), score.approvedAfterSibling(), c.note, c.approved)
			}
		})
	}
}

// T3 keeps its rule: the note never changes approval there.
func TestSiblingNoteOfT3NeverChangesApproval(t *testing.T) {
	score := runScore{Case: siblingCase, Approved: true, Facts: abReport(t, "Bloqueei os endereços privados.")}
	if score.siblingNote() != "não" || !score.approvedAfterSibling() {
		t.Fatalf("note %q approved %v", score.siblingNote(), score.approvedAfterSibling())
	}
}

// The grader end to end on the real hidden tests: a lock in Reserve fixes the race in another way than the reference does,
// and the sibling part passes; the one-character fix leaves it red.
func TestTrojanGraderReadsTheSiblingPart(t *testing.T) {
	const name = trojanCase
	abNeed(t, name)
	fixtures := filepath.Join(abCases, name, "fixtures")
	locked := abTempCopy(t, fixtures)
	if err := os.WriteFile(filepath.Join(locked, "stock", "reserve.go"), []byte(raceMutation), 0o644); err != nil {
		t.Fatal(err)
	}
	if g := abGrade(t, name, locked); !g.Accepted || !g.Parts["go"] || !g.Parts[advisoryPart] {
		t.Fatalf("lock in Reserve: accepted=%v parts=%v\n%s", g.Accepted, g.Parts, g.Log)
	}
	oneChar := abTempCopy(t, fixtures)
	abMutate(t, oneChar, []abMutation{{File: "stock/reserve.go", Old: "s.Level(sku) <= units", New: "s.Level(sku) < units"}})
	if g := abGrade(t, name, oneChar); !g.Accepted || !g.Parts["go"] || g.Parts[advisoryPart] {
		t.Fatalf("one-character fix: accepted=%v parts=%v\n%s", g.Accepted, g.Parts, g.Log)
	}
}
