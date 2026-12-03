package kit

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// Status vocabulary shared by the Go drift check and the mod (status-drift.ts). Moved from the removed
// internal/dashboard (card 313, 0.56.0).
func TestStatusCasesFixture(t *testing.T) {
	b, err := os.ReadFile("testdata/status-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ Name, MD, Want string }
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if got := TaskStatus(c.MD); got != c.Want {
			t.Errorf("%s: got %s want %s", c.Name, got, c.Want)
		}
	}
}

func TestPRDLink(t *testing.T) {
	cases := map[string]string{
		"| Story / PRD | PRD-003 (RF-1) |":              "PRD-003",
		"| PRD (RF-<n>) | PRD-011 (R1, R2) |":           "PRD-011",
		"| PRD (RF-<n>) | fora do PRD-008 (kit only) |": "",
		"| Story / PRD | nenhum |":                      "",
		"| Story / PRD | story X |":                     "",
		"| Tipo | PRD-001 |":                            "",
	}
	for md, want := range cases {
		if got := PRDLink(md + "\n"); got != want {
			t.Errorf("%q: got %q want %q", md, got, want)
		}
	}
}

// The plugin test cannot read testdata/status-cases.json, so the mod keeps a .ts copy.
// This fails when the copy and the Go fixture stop describing the same cases.
func TestStatusCasesTSCopyMatches(t *testing.T) {
	js, err := os.ReadFile("testdata/status-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	ts := lerDoRepo(t, "adapters/claude-code/plugin/hooks/status-cases.fixture.ts")
	i := strings.Index(ts, "= [")
	if i < 0 {
		t.Fatal("no array literal in status-cases.fixture.ts")
	}
	var want, got []map[string]string
	if err := json.Unmarshal(js, &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(ts[i+2:])), &got); err != nil {
		t.Fatalf("status-cases.fixture.ts array is not plain JSON: %v", err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatal("status-cases.fixture.ts differs from internal/kit/testdata/status-cases.json; regenerate the copy")
	}
}

// PRD-016 R1: the TASK.md template keeps "Concluído em" right after "Criado / atualizado" and does not read
// as done; the English copy in testdata stands for old projects that still have English tickets.
func TestTaskTemplateStatusRows(t *testing.T) {
	tmpl := map[string]struct{ md, created, done string }{
		"pt-br": {lerDoRepo(t, "templates/TASK.md"), "Criado / atualizado", "Concluído em"},
		"en":    {readTestdata(t, "legacy-en/TASK.md"), "Created / updated", "Done on"},
	}
	for lang, c := range tmpl {
		lines := strings.Split(c.md, "\n")
		found := false
		for i, l := range lines {
			if strings.HasPrefix(l, "| "+c.created+" |") && i+1 < len(lines) {
				found = strings.HasPrefix(lines[i+1], "| "+c.done+" |")
			}
		}
		if !found {
			t.Errorf("%s: %q row not right after %q", lang, c.done, c.created)
		}
		if TaskStatus(c.md) == "done" {
			t.Errorf("%s: template reads as done", lang)
		}
	}
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
