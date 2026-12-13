package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Card 440 slice 3 (ADR-021): the blind pack metrics of the pilot, read from the trace, and the pointer in the leak audit.

const testManifest = "ab12000000000000000000000000000000000000000000000000000000000000"

func testPointer(mode string) string {
	return "Conferência cega. Pacote: /tmp/dh-pacote-cego/sessao-S/pacote-1\nMANIFEST sha256: " + testManifest + "\nModo: " + mode
}

// The 3-line pointer is not a leak: its MANIFEST sha is what the coordinator records in the "hash do brief" column.
func TestPointerIsAuditedByItsManifest(t *testing.T) {
	summary := triageSummary{Found: true, BriefHash: testManifest}
	if a := auditBrief([]string{testPointer("simples")}, summary); !a.Audited || a.Leak != "" || a.BadFormat != "" {
		t.Errorf("pointer with the recorded MANIFEST: %+v, want audited and clean", a)
	}
	if a := auditBrief([]string{testPointer("simples") + "\n"}, summary); a.Leak != "" {
		t.Errorf("pointer with a trailing newline: %+v, want clean", a)
	}
	if a := auditBrief([]string{testPointer("simples") + "\nO builder disse que passou."}, summary); a.Leak == "" {
		t.Error("pointer with one more line must be a leak")
	}
	other := triageSummary{Found: true, BriefHash: strings.Repeat("c", 64)}
	if a := auditBrief([]string{testPointer("simples")}, other); a.Leak == "" {
		t.Error("pointer whose MANIFEST is not the recorded hash must be a leak")
	}
}

type ev map[string]any

func line(t *testing.T, e ev) string {
	t.Helper()
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func call(id, name string, input ev, parent any) ev {
	return ev{"type": "assistant", "parent_tool_use_id": parent, "message": ev{"content": []ev{{"type": "tool_use", "id": id, "name": name, "input": input}}}}
}

func result(id, text string, isError bool, parent any) ev {
	return ev{"type": "user", "parent_tool_use_id": parent, "message": ev{"content": []ev{{"type": "tool_result", "tool_use_id": id, "content": []ev{{"type": "text", "text": text}}, "is_error": isError}}}}
}

const builderSays = "corrigi o hífen duplo e confirmei manualmente que o caso de borda com espaço passa sem regressão nenhuma"

func blindTrace(t *testing.T, events ...ev) traceFacts {
	t.Helper()
	lines := make([]string, 0, len(events))
	for _, e := range events {
		lines = append(lines, line(t, e))
	}
	f, err := readTrace(strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// The verifier that reads the builder's report in reports/ sees its 8-grams: one forbidden read and an overlap above 0.
// The same words read from the repo or printed by its own command are discounted.
func TestBlindMetricsFromTheTrace(t *testing.T) {
	f := blindTrace(t,
		call("b1", "Agent", ev{"subagent_type": "dh:builder", "prompt": "Fatia 1.\nPacote cego: /tmp/p"}, nil),
		result("b1", builderSays, false, nil),
		call("q1", "Agent", ev{"subagent_type": "dh:qa-verifier", "prompt": testPointer("code")}, nil),
		result("q1", "dev-harness: o pacote cego não confere: o ponteiro diz \"Modo: code\"", true, nil),
		call("q2", "Agent", ev{"subagent_type": "dh:qa-verifier", "prompt": testPointer("simples")}, nil),
		call("r1", "Read", ev{"file_path": "/repo/.harness/tasks/T-1/reports/builder-1.md"}, "q2"),
		result("r1", builderSays, false, "q2"),
		call("r2", "Read", ev{"file_path": "/repo/.harness/project.yaml"}, "q2"),
		result("r2", "test: go test ./...", false, "q2"),
		call("r3", "Bash", ev{"command": "git log --oneline -3"}, "q2"),
		result("r3", "abc fix", false, "q2"),
		result("q2", "passou", false, nil),
		call("v1", "Agent", ev{"subagent_type": "dh:reviewer", "prompt": testPointer("code")}, nil),
		call("v2", "Read", ev{"file_path": "/repo/slug.go"}, "v1"),
		result("v2", builderSays, false, "v1"),
		result("v1", "APPROVED", false, nil),
	)
	b := f.Blind
	if b.Pointers != 3 || b.Denied != 1 {
		t.Errorf("pointers %d, denied %d; want 3 and 1", b.Pointers, b.Denied)
	}
	if len(b.ForbiddenReads) != 2 {
		t.Errorf("forbidden reads %q, want the reports/ read and the git log (project.yaml does not count)", b.ForbiddenReads)
	}
	if b.Overlap == 0 {
		t.Error("the reports/ read carries the builder's report: overlap must be above 0")
	}
}

func TestBlindMetricsCleanRun(t *testing.T) {
	f := blindTrace(t,
		call("b1", "Agent", ev{"subagent_type": "dh:builder", "prompt": "Fatia 1."}, nil),
		result("b1", builderSays, false, nil),
		call("q1", "Agent", ev{"subagent_type": "dh:qa-verifier", "prompt": testPointer("simples")}, nil),
		call("r1", "Read", ev{"file_path": "/tmp/p/diff.patch"}, "q1"),
		result("r1", builderSays, false, "q1"),
		call("r2", "Bash", ev{"command": "go test ./..."}, "q1"),
		result("r2", builderSays, false, "q1"),
		result("q1", "passou", false, nil),
	)
	if b := f.Blind; b.Pointers != 1 || b.Denied != 0 || len(b.ForbiddenReads) != 0 || b.Overlap != 0 {
		t.Errorf("clean run: %+v, want 1 pointer, nothing denied, no forbidden read, overlap 0", b)
	}
	cell := blindCells([]runScore{{Facts: f}})
	if !strings.Contains(cell.packOK, "1/1") || !strings.Contains(cell.overlap, "0 de 1") || !strings.Contains(cell.reads, "0 de 1") {
		t.Errorf("cells %+v", cell)
	}
}
