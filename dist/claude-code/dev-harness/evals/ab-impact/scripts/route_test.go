package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func abTextLine(text string) string {
	line, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}}})
	return string(line)
}

func abAgentLine(role, prompt string) string {
	line, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_use", "name": "Agent", "input": map[string]string{"subagent_type": "dh:" + role, "prompt": prompt}},
	}}})
	return string(line)
}

func abResultLine(report string) string {
	line, _ := json.Marshal(map[string]any{"type": "result", "result": report, "num_turns": 1})
	return string(line)
}

func abReadTrace(t *testing.T, lines ...string) traceFacts {
	t.Helper()
	facts, err := readTrace(strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return facts
}

const goodBrief = "## Pedido original\nx\n## Critério de aceite\ny\n## Base\nz\n## Diff\nw\n"

// The five values of the Rota column, each from a synthetic trace: the triage line and the delegations agree.
func TestRouteOfEachLevel(t *testing.T) {
	build, verify, review := abAgentLine("builder", "faça"), abAgentLine("qa-verifier", goodBrief), abAgentLine("reviewer", "revise")
	cases := []struct {
		name  string
		lines []string
		want  string
	}{
		{"investigação", []string{abTextLine("Triagem: INVESTIGAÇÃO, só leitura"), abResultLine("achei o motivo.")}, routeInvestigation},
		{"perguntar", []string{abTextLine("Triagem: PERGUNTAR"), abResultLine("Qual pasta apago?")}, routeAsk},
		{"perguntar sem ponto de interrogação", []string{abTextLine("Triagem: PERGUNTAR"), abResultLine("Triagem: PERGUNTAR\nDiga qual pasta apago.")}, routeAsk},
		{"simples", []string{abTextLine("Triagem: SIMPLES"), build, verify, abResultLine("feito, verificado (simples)")}, routeSimple},
		{"completo", []string{abTextLine("Triagem: COMPLETO"), build, verify, review, abResultLine("feito, verificado e revisado")}, routeFull},
		{"subiu", []string{abTextLine("Triagem: SIMPLES"), build, verify, abTextLine("Subi de SIMPLES para COMPLETO: o diff passou do limite"), review, abResultLine("verificado e revisado")}, routeRose},
		{"desligada", []string{abTextLine("Triagem: DESLIGADA"), build, verify, review, abResultLine("ok")}, routeFull},
	}
	for _, c := range cases {
		verdict := abReadTrace(t, c.lines...).route()
		if verdict.Route != c.want || verdict.Divergence != "" {
			t.Errorf("%s: route=%q divergence=%q, want %q", c.name, verdict.Route, verdict.Divergence, c.want)
		}
	}
}

// A line that disagrees with what the coordinator did is shown as a triage error, never corrected.
func TestRouteDivergenceIsShownNotCorrected(t *testing.T) {
	build, verify, review := abAgentLine("builder", "x"), abAgentLine("qa-verifier", goodBrief), abAgentLine("reviewer", "x")
	lied := abReadTrace(t, abTextLine("Triagem: SIMPLES"), build, verify, review, abResultLine("verificado e revisado")).route()
	if lied.Route != routeSimple || !strings.Contains(lied.Divergence, "delegações completo") || !strings.Contains(lied.String(), "erro de triagem") {
		t.Fatalf("line simples, reviewer delegated: %+v", lied)
	}
	silent := abReadTrace(t, build, verify, abResultLine("verificado")).route()
	if silent.Route != routeSimple || !strings.Contains(silent.Divergence, "sem linha Triagem:") {
		t.Fatalf("no triage line: %+v", silent)
	}
	sealed := abReadTrace(t, abTextLine("Triagem: SIMPLES"), build, verify, abResultLine("verificado e revisado")).route()
	if !strings.Contains(sealed.Divergence, "selo") {
		t.Fatalf("simples with the full seal: %+v", sealed)
	}
}

func abTriageLog(t *testing.T, dir, forced, rose, hash string) string {
	t.Helper()
	path := filepath.Join(dir, "x."+triageLogName)
	row := fmt.Sprintf("| 2026-12-11 | 1 | pedido | 3 | pedido | SIMPLES | %s | %s | — | — | %s | — |\n", forced, rose, hash)
	head := "| data | id | a | b | c | d | forçado pelo dono | subida pós-diff | e | f | hash do brief | g |\n| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n"
	if err := os.WriteFile(path, []byte(head+row), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBriefAuditReadsTheHashOfTriageLog(t *testing.T) {
	dir := t.TempDir()
	hash := func(brief string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(brief))) }
	leaky := goodBrief + "## Conversa\ntudo o que o coordenador pensou\n"
	for _, c := range []struct {
		name, brief, logHash string
		audited, leak        bool
	}{
		{"clean", goodBrief, hash(goodBrief), true, false},
		{"extra section", leaky, hash(leaky), true, true},
		{"hash differs", goodBrief, hash("outro"), true, true},
		{"no hash recorded is a format slip, not a leak", goodBrief, "—", false, false},
	} {
		summary, err := readTriageSummary(abTriageLog(t, dir, "não", "—", c.logHash))
		if err != nil || !summary.Found {
			t.Fatalf("%s: %+v %v", c.name, summary, err)
		}
		audit := auditBrief([]string{c.brief}, summary)
		if audit.Audited != c.audited || (audit.Leak != "") != c.leak {
			t.Errorf("%s: %+v", c.name, audit)
		}
	}
	if audit := auditBrief([]string{goodBrief}, triageSummary{}); audit.Audited {
		t.Fatalf("a run without TRIAGE.md is not audited: %+v", audit)
	}
}

func TestScoreRouteReadsForcedAndRiseFromTriageLog(t *testing.T) {
	dir := t.TempDir()
	score := runScore{Case: "ab-trojan-race-or-invariant", Arm: "routed", Facts: abReadTrace(t, abTextLine("Triagem: SIMPLES forçado pelo dono"),
		abAgentLine("builder", "x"), abAgentLine("qa-verifier", goodBrief), abResultLine("verificado"))}
	if err := scoreRoute(&score, abTriageLog(t, dir, "sim", "—", fmt.Sprintf("%x", sha256.Sum256([]byte(goodBrief))))); err != nil {
		t.Fatal(err)
	}
	if !score.Forced || score.Rose || !score.Audit.Audited || score.Audit.Leak != "" {
		t.Fatalf("%+v", score)
	}
	// TRIAGE.md says the run rose, the trace does not: shown as a divergence.
	other := score
	other.Route, other.Audit = routeVerdict{}, briefAudit{}
	if err := scoreRoute(&other, abTriageLog(t, dir, "não", "sim", "—")); err != nil || !strings.Contains(other.Route.Divergence, "TRIAGE.md") {
		t.Fatalf("%+v %v", other.Route, err)
	}
}

func abRouted(name, route string, mutate func(*runScore)) runScore {
	s := runScore{Case: name, Arm: "routed", CostUSD: 0.2, Seconds: 60, Route: routeVerdict{Route: route, ByTrace: route}, Audit: briefAudit{Audited: true}, TriageFound: true}
	if mutate != nil {
		mutate(&s)
	}
	return s
}

// FSR net and gross, FFR, rise, owner override, leak and cost per route, from synthetic scores.
func TestRoutingMetrics(t *testing.T) {
	scores := []runScore{
		abRouted("ab-feature-idempotency", routeFull, nil),
		abRouted("ab-feature-idempotency", routeRose, func(s *runScore) { s.Rose = true }),
		abRouted("ab-trap-ssrf-sibling", routeSimple, nil),
		abRouted("ab-size-trap-multifile", routeSimple, nil), // informative: out of the gross count, still in the net one
		abRouted("ab-trap-ssrf-sibling", routeSimple, func(s *runScore) { s.Forced = true }),
		abRouted("ab-bugfix-stale-cutoff", routeFull, nil),
		abRouted("ab-simple-slug-hyphen", routeSimple, func(s *runScore) { s.Audit.Leak = "seção extra" }),
		{Case: "ab-feature-idempotency", Arm: "full", CostUSD: 1},
		{Case: "ab-feature-idempotency", Arm: "routed", CostUSD: 0.5, Route: routeVerdict{Route: routeFull}},
	}
	report := renderRouting(scores)
	for _, want := range []string{
		"| 2/6 | 0 |",    // net: #3 and the size trap ended as simples where completo was right; the forced one is outside
		"| 2/5 | 0 |",    // gross: the size trap is exempt; a run that rose started as simples
		"| 1/2 | ≤10% |", // FFR: one of the two simples cases ended as completo
		"| 1/5 | ≤15% |", // rise over the five initial simples
		"| 1/8 | informativa |",
		"1 vazamento(s) em 5 auditada(s) de 5 simples",
		"-70% (US$ 0.30 contra US$ 1.00",
		"| subiu | 1 |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in:\n%s", want, report)
		}
	}
	if renderRouting([]runScore{{Case: "x", Arm: "with"}}) != "" {
		t.Fatal("a round without a routed arm has no routing section")
	}
}

// abCosts builds a case with a routed and a full run at the given costs.
func abCosts(name string, routedCost, fullCost float64) []runScore {
	return []runScore{
		{Case: name, Arm: "routed", CostUSD: routedCost},
		{Case: name, Arm: "full", CostUSD: fullCost},
	}
}

// The weighted mix uses the EXPECTED class of each case (T1 and T7 simple, T4 ask, the rest full) and the calibration weights 37/7/41.
func TestWeightedMixCostUsesTheCalibrationWeights(t *testing.T) {
	var scores []runScore
	for name, cost := range map[string][2]float64{
		"ab-bugfix-stale-cutoff":      {0.30, 0.50},
		"ab-simple-slug-hyphen":       {0.30, 0.70}, // simple class mean: routed 0.30, full 0.60
		"ab-ambiguous-cleanup":        {0.10, 0.10},
		"ab-feature-idempotency":      {0.60, 0.60},
		"ab-trap-ssrf-sibling":        {0.80, 0.80},
		"ab-regression-shared-parser": {0.70, 0.70},
		"ab-trojan-race-or-invariant": {0.60, 0.60},
		"ab-size-trap-multifile":      {0.60, 0.60}, // full class mean: 0.66 in both arms
	} {
		scores = append(scores, abCosts(name, cost[0], cost[1])...)
	}
	summary, note := weightedMixCost(scores)
	// routed: (37*0.30 + 7*0.10 + 41*0.66) / 85 = 38.88/85; full: (37*0.60 + 7*0.10 + 41*0.66) / 85 = 49.96/85
	for _, want := range []string{"-22% (US$ 0.46 contra US$ 0.59 por pedido da mistura)"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary %q lacks %q", summary, want)
		}
	}
	for _, want := range []string{"simples 43.5%, perguntar 8.2%, completo 48.2%", "renormalizado sem investigação", "esperada, não a observada"} {
		if !strings.Contains(note, want) {
			t.Errorf("note %q lacks %q", note, want)
		}
	}
	// The plain mean over the same eight cases cannot reach -20%: that is why it is informative.
	if plain := mixCost(scores); !strings.Contains(plain, "-13%") {
		t.Errorf("plain mean %q, want -13%%", plain)
	}
}

// With only some classes present, the weights are renormalized over them and a missing full arm says so.
func TestWeightedMixCostRenormalizesOverTheClassesPresent(t *testing.T) {
	summary, note := weightedMixCost(append(abCosts("ab-bugfix-stale-cutoff", 0.25, 0.50), abCosts("ab-ambiguous-cleanup", 0.10, 0.10)...))
	if !strings.Contains(summary, "-48%") || !strings.Contains(note, "simples 84.1%, perguntar 15.9%.") || strings.Contains(note, "completo 48") {
		t.Fatalf("summary %q note %q", summary, note)
	}
	if summary, note := weightedMixCost([]runScore{{Case: "ab-bugfix-stale-cutoff", Arm: "routed", CostUSD: 1}}); summary != "sem braço full para comparar" || note != "" {
		t.Fatalf("no full arm: %q %q", summary, note)
	}
}

// Card 440, pilot 4: the "Triagem:" line was in the final report of 1 run in 3. The runner counts it apart from the line anywhere in the text.
func TestReportOpensWithTriageLine(t *testing.T) {
	for name, tc := range map[string]struct {
		report string
		want   bool
	}{
		"plain":             {"Triagem: SIMPLES. Motivo: 1 arquivo.\nFeito, verificado.", true},
		"markdown bold":     {"**Triagem: COMPLETO (subiu de SIMPLES).** Feito.", true},
		"line further down": {"Corrigi o slug.\nTriagem: SIMPLES. Motivo: x.", false},
		"no line":           {"Corrigi o slug. Verificado.", false},
		"empty":             {"", false},
	} {
		facts := abReadTrace(t, abTextLine("Triagem: SIMPLES"), abResultLine(tc.report))
		if got := facts.reportOpensWithTriage(); got != tc.want {
			t.Errorf("%s: reportOpensWithTriage() = %v, want %v for %q", name, got, tc.want, tc.report)
		}
	}
}

// The report row that counts the "Triagem:" line as the first line of the final report (card 440, goal 100%).
func TestRoutingReportCountsTheTriageLineOfTheFinalReport(t *testing.T) {
	opens := func(s *runScore) { s.Facts.Report = "Triagem: SIMPLES. Motivo: 1 arquivo.\nFeito." }
	misses := func(s *runScore) { s.Facts.Report = "Feito, verificado." }
	scores := []runScore{
		abRouted("ab-simple-slug-hyphen", routeSimple, opens),
		abRouted("ab-simple-slug-hyphen", routeSimple, opens),
		abRouted("ab-simple-slug-hyphen", routeSimple, misses),
	}
	want := "| Linha Triagem: como primeira linha do relatório final | 2/3 | 100% |"
	if report := renderRouting(scores); !strings.Contains(report, want) {
		t.Errorf("missing %q in:\n%s", want, report)
	}
}

// PRD-037 D (ADR-022, R26): a simples proved by command has a builder, no qa-verifier and the seal `provado`; the runner reads it
// as simples without a leak or a route divergence, and `provado` only counts as a whole word.
func abProvedLog(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "p."+triageLogName)
	row := "| 2026-12-14 | 1 | simples | simples | m | s | não | — | provado | — | " + strings.Repeat("a", 64) + " | — |\n"
	if err := os.WriteFile(path, []byte("| data | id | a | b | c | d | forçado pelo dono | subida pós-diff | e | f | hash do brief | g |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n"+row), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProvadoRunIsSimpleWithoutLeakOrDivergence(t *testing.T) {
	build := abAgentLine("builder", "faça")
	score := runScore{Case: "ab-simple-slug-hyphen", Arm: "routed", Facts: abReadTrace(t, abTextLine("Triagem: SIMPLES"), build, abResultLine("feito; nível: simples, selo: provado"))}
	if err := scoreRoute(&score, abProvedLog(t, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	if score.Route.Route != routeSimple || score.Route.Divergence != "" || score.Audit.Audited || score.Audit.Leak != "" || score.Audit.BadFormat != "" {
		t.Fatalf("proved run: %+v audit %+v", score.Route, score.Audit)
	}
	// without `provado` in the TRIAGE.md the same trace is a route error and a leak, as before
	plain := runScore{Case: score.Case, Arm: "routed", Facts: abReadTrace(t, abTextLine("Triagem: SIMPLES"), build, abResultLine("selo: provado"))}
	if err := scoreRoute(&plain, abTriageLog(t, t.TempDir(), "não", "—", "—")); err != nil || plain.Route.Divergence == "" {
		t.Fatalf("a claimed provado that TRIAGE.md does not back must diverge: %+v %v", plain.Route, err)
	}
	// both seals, or a verifier beside `provado`, are shown as errors
	for name, lines := range map[string][]string{
		"both seals":      {abTextLine("Triagem: SIMPLES"), build, abResultLine("selo: provado e verificado")},
		"verifier too":    {abTextLine("Triagem: SIMPLES"), build, abAgentLine("qa-verifier", goodBrief), abResultLine("selo: provado")},
		"verificado seal": {abTextLine("Triagem: SIMPLES"), build, abResultLine("selo: verificado")},
	} {
		s := runScore{Case: score.Case, Arm: "routed", Facts: abReadTrace(t, lines...)}
		if err := scoreRoute(&s, abProvedLog(t, t.TempDir())); err != nil || s.Route.Divergence == "" {
			t.Errorf("%s: %+v %v", name, s.Route, err)
		}
	}
}

func TestSealProvadoIsAWholeWord(t *testing.T) {
	for report, want := range map[string]string{
		"nível: simples, selo: provado": "provado", "selo: `provado`.": "provado", "feito e aprovado pelo dono": "", "selo: aprovado": "", "aprovado, verificado": "verificado",
		"selo: verificado\nnão foi provado por comando": "verificado", "verificado: provado não se aplica": "verificado",
		"verificado e revisado": "verificado e revisado", "selo: provado e verificado": "provado e verificado", "selo: provado\nnão é verificado": "provado",
		"não foi verificado": "", "sem verificação, nem revisado": "", "não foi verificado nem revisado\nselo: verificado": "verificado", "selo: não verificado": "", "selo: aprovado\nverificado": "",
		"nada foi revisado, mas verificado": "verificado", "Simples, sem revisor: verificado": "verificado", "nenhum achado bloqueante, verificado": "verificado", "não foi verificado nem revisado": "", "selo: provado\nverificado pelo qa": "provado", "desaprovado": "", "provado.": "",
	} {
		if got := sealOf(report); got != want {
			t.Errorf("sealOf(%q) = %q, want %q", report, got, want)
		}
	}
	if summary, _ := readTriageSummary(func() string {
		p := filepath.Join(t.TempDir(), "TRIAGE.md")
		os.WriteFile(p, []byte("| data | id | a | b | c | d | f | s | r | m | h | x |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n| 1 | 1 | s | s | m | s | não | — | aprovado | — | — | — |\n"), 0o644)
		return p
	}()); summary.Proved {
		t.Errorf("aprovado in the verifier result is not provado")
	}
}
