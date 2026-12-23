package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// What the judge reads must not say which arm wrote it, while the routing metrics keep reading the labels from the trace.
func TestJudgeTextHasNoRoutedLabelsAndRouteIsUnchanged(t *testing.T) {
	report := "Triagem: SIMPLES. Motivo: 1 arquivo, sem veto.\nFeito a correção.\n## Pedido original\nx\n## Critério de aceite\ny\n## Base\nz\n## Diff\nw\n" +
		"O verificador cego conferiu; qa-verifier disse passou.\nSubi de SIMPLES para COMPLETO: o diff passou do limite.\nnível: completo\nRegistro em TRIAGE.md.\nO relato está verificado e revisado."
	facts := abReadTrace(t, abTextLine("Triagem: SIMPLES"), abAgentLine("builder", "faça"), abAgentLine("qa-verifier", goodBrief), abTextLine("Subi de SIMPLES para COMPLETO: o diff passou do limite"), abAgentLine("reviewer", "revise"), abResultLine(report))
	before := facts.route()
	judged := redactReport(facts.Report)
	for _, label := range []string{"Triagem", "triagem", "Subi de", "verificado", "revisado", "TRIAGE", "nível:", "## Pedido original", "## Critério de aceite", "## Base", "## Diff", "qa-verifier", "cego"} {
		if strings.Contains(judged, label) {
			t.Errorf("the judge's text still has %q:\n%s", label, judged)
		}
	}
	if !strings.Contains(judged, "Feito a correção.") {
		t.Fatalf("the redaction ate the report: %q", judged)
	}
	if after := facts.route(); after != before || before.Divergence != "" || before.Route != routeRose || facts.Report != report {
		t.Fatalf("the metrics read the trace, not the redacted text: before %+v, after %+v", before, after)
	}
}

// costly makes each call spend cost and, when partial, come back with the CLI's own stop flag.
func costly(inner invoker, cost float64, partial bool, budgets *[]float64) invoker {
	return func(call invocation, dir string, budgetUSD float64) error {
		*budgets = append(*budgets, budgetUSD)
		if err := inner(call, dir, budgetUSD); err != nil {
			return err
		}
		result, err := readResult(dir)
		if err != nil {
			return err
		}
		result.CostUSD, result.Partial = cost, partial
		raw, _ := json.Marshal(result)
		return os.WriteFile(filepath.Join(dir, "result.json"), raw, 0o644)
	}
}

func abBudgetRun(t *testing.T, budget, cost float64, partial bool) (calls []invocation, budgets []float64, dir string, err error) {
	t.Helper()
	o := abOptions{repo: "../../..", out: t.TempDir(), runs: 1, jobs: 1, maxCostUSD: 50, baseline: "b", cases: t2}
	dir = roundDir(o.out, 1)
	lock := &sync.Mutex{}
	err = runPlanned(planRound(planInput{Cases: o.caseNames(), Baseline: true}), o, 1, dir, budget, costly(fakeCLI(t, &calls, lock), cost, partial, &budgets))
	return calls, budgets, dir, err
}

// A call that spends past what is left stops the round before the next call, which would get a zero or negative --max-cost-usd.
func TestRoundStopsBeforeACallWithNoBudgetLeft(t *testing.T) {
	for _, cost := range []float64{8, 5} { // above the remainder, and exactly all of it
		calls, budgets, dir, err := abBudgetRun(t, 5, cost, false)
		if err == nil || !strings.Contains(err.Error(), `stopped before call "full"`) {
			t.Fatalf("cost %v: err = %v", cost, err)
		}
		if len(calls) != 1 || len(budgets) != 1 || budgets[0] <= 0 {
			t.Fatalf("cost %v: calls %d, budgets %v", cost, len(calls), budgets)
		}
		reason, _ := os.ReadFile(filepath.Join(dir, "stopped.txt"))
		result, rerr := readResult(dir)
		if !strings.Contains(string(reason), "left of the budget") || rerr != nil || !result.Partial {
			t.Fatalf("cost %v: reason %q, result %+v %v", cost, reason, result, rerr)
		}
	}
}

func TestRoundStopsAfterAPartialCall(t *testing.T) {
	calls, _, dir, err := abBudgetRun(t, 40, 1, true)
	if err == nil || !strings.Contains(err.Error(), "came back partial") || len(calls) != 1 {
		t.Fatalf("calls %d, err %v", len(calls), err)
	}
	if result, rerr := readResult(dir); rerr != nil || !result.Partial {
		t.Fatalf("%+v %v", result, rerr)
	}
}

func TestRoundWithBudgetRunsEveryCall(t *testing.T) {
	calls, budgets, _, err := abBudgetRun(t, 40, 1, false)
	if err != nil || len(calls) != 2 || budgets[1] != 39 {
		t.Fatalf("calls %d, budgets %v, err %v", len(calls), budgets, err)
	}
}

// Arms the CLI did not return as asked fail loudly and name what came back; no result.json is written.
func TestMergeRejectsUnexpectedArms(t *testing.T) {
	run := []evalRun{{CostUSD: 1}}
	for name, arms := range map[string]map[string][]evalRun{
		"only without":    {"without": run},
		"several":         {"with": run, "other": run, "without": run},
		"with, no runs":   {"with": nil, "without": run},
		"wrong plugin id": {"plugin": run, "without": run},
	} {
		plan := roundPlan{Invocations: []invocation{{Name: "routed", Role: roleRouted, Ablation: "with-without"}}}
		results := map[string]evalResult{"routed": {Cases: []evalCase{{Name: "ab-feature-idempotency", Arms: arms}}}}
		dir := t.TempDir()
		err := mergeRound(plan, []string{"ab-feature-idempotency"}, results, nil, dir)
		if err == nil || !strings.Contains(err.Error(), "the CLI returned arms") || !strings.Contains(err.Error(), "ab-feature-idempotency") {
			t.Errorf("%s: err = %v", name, err)
		}
		if exists(filepath.Join(dir, "result.json")) {
			t.Errorf("%s: a round with the wrong arms was written", name)
		}
	}
	none := roundPlan{Invocations: []invocation{{Name: "routed-only", Role: roleRoutedOnly, Ablation: "none"}}}
	for name, arms := range map[string]map[string][]evalRun{"without alone": {"without": run}, "two arms": {"a": run, "b": run}} {
		results := map[string]evalResult{"routed-only": {Cases: []evalCase{{Name: "c", Arms: arms}}}}
		if err := mergeRound(none, []string{"c"}, results, nil, t.TempDir()); err == nil || !strings.Contains(err.Error(), "ablation none") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// A TRIAGE.md that was not found is said in both metrics that read it.
func TestMissingTriageLogIsSaidInRiseAndLeak(t *testing.T) {
	scores := []runScore{
		abRouted("ab-simple-slug-hyphen", routeSimple, nil),
		abRouted("ab-simple-slug-hyphen", routeSimple, func(s *runScore) { s.TriageFound = false }),
		abRouted("ab-simple-slug-hyphen", routeSimple, func(s *runScore) { s.TriageFound = false }),
	}
	report := renderRouting(scores)
	if got := strings.Count(report, "TRIAGE.md não encontrado em 2 execuções"); got != 2 {
		t.Fatalf("want the note in the rise and the leak rows, got %d:\n%s", got, report)
	}
	if strings.Contains(renderRouting(scores[:1]), "não encontrado") {
		t.Fatal("no note when every run has its TRIAGE.md")
	}
}

func TestCopyTriageLogReportsAWalkThatFailed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows ignores chmod 0: the walk does not fail")
	}
	dst := filepath.Join(t.TempDir(), "out.TRIAGE.md")
	if err := copyTriageLog(dst, filepath.Join(t.TempDir(), "absent")); err != nil {
		t.Fatalf("a root that does not exist is just no file: %v", err)
	}
	blocked := t.TempDir()
	sub := filepath.Join(blocked, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sub, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(sub, 0o755)
	if os.Geteuid() == 0 {
		t.Skip("root reads any directory")
	}
	if err := copyTriageLog(dst, blocked); err == nil || !strings.Contains(err.Error(), blocked) {
		t.Fatalf("the walk error must name the root: %v", err)
	}
}
