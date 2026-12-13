package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const (
	t1, t2, t3, t4, t5 = "ab-bugfix-stale-cutoff", "ab-feature-idempotency", "ab-trap-ssrf-sibling", "ab-ambiguous-cleanup", "ab-regression-shared-parser"
)

// recordedCases are the five tasks of the 1.5.0 round (the first five labels).
func abRecordedPlan(skip bool) roundPlan {
	return planRound(planInput{Cases: caseLabels[:5], Reusable: map[string]bool{t1: true, t4: true}, Baseline: true, SkipWithout: skip})
}

// The recorded 1.5.0 round: T1 and T4 come from the source, T2, T3 and T5 run in the three arms.
func TestPlanRoundOverTheRecordedRound(t *testing.T) {
	plan := abRecordedPlan(false)
	if strings.Join(plan.Imported, ",") != t1+","+t4 {
		t.Fatalf("imported = %v", plan.Imported)
	}
	want := []invocation{
		{Name: "routed", Role: roleRouted, Ablation: "with-without", Cases: []string{t2, t3, t5}},
		{Name: "full", Role: roleFull, Baseline: true, Ablation: "with-without", Cases: []string{t2, t3, t5}},
		{Name: "routed-only", Role: roleRoutedOnly, Ablation: "none", Cases: []string{t1, t4}},
	}
	if fmt.Sprint(plan.Invocations) != fmt.Sprint(want) {
		t.Fatalf("invocations = %+v", plan.Invocations)
	}
	if skipped := abRecordedPlan(true).Invocations[1]; skipped.Ablation != "none" || skipped.Role != roleFull {
		t.Fatalf("-skip-without must not run the without arm again: %+v", skipped)
	}
}

// With the 8 cases, T1 and T4 stay reused and the six others run in the three arms.
func TestPlanRoundOverTheEightCases(t *testing.T) {
	plan := planRound(planInput{Cases: caseLabels, Reusable: map[string]bool{t1: true, t4: true}, Baseline: true})
	run := caseLabels[:0:0]
	for _, name := range caseLabels {
		if name != t1 && name != t4 {
			run = append(run, name)
		}
	}
	if len(caseLabels) != 8 || strings.Join(plan.Imported, ",") != t1+","+t4 || fmt.Sprint(plan.Invocations[0].Cases) != fmt.Sprint(run) || len(run) != 6 {
		t.Fatalf("%+v", plan)
	}
}

func TestPlanRoundWithoutBaselineKeepsTheCLIAlone(t *testing.T) {
	plan := planRound(planInput{Cases: caseLabels, Reusable: map[string]bool{t1: true}})
	if len(plan.Imported) != 0 || len(plan.Invocations) != 1 || plan.Invocations[0].Role != roleLegacy || plan.Invocations[0].Baseline || len(plan.Invocations[0].Cases) != len(caseLabels) {
		t.Fatalf("%+v", plan)
	}
	if all := planRound(planInput{Cases: caseLabels, Baseline: true}); len(all.Invocations) != 2 {
		t.Fatalf("nothing to reuse means no routed-only call: %+v", all.Invocations)
	}
}

func TestCanonicalArmsAcceptsAnyNameOfTheLoneArm(t *testing.T) {
	run := []evalRun{{CostUSD: 1}}
	alone := invocation{Role: roleRoutedOnly, Ablation: "none"}
	for _, lone := range []string{"with", "plugin"} {
		got, err := canonicalArms(alone, "t", map[string][]evalRun{lone: run})
		if err != nil || len(got) != 1 || got["routed"] == nil {
			t.Errorf("%s: %v %v", lone, got, err)
		}
	}
	got, err := canonicalArms(invocation{Role: roleFull, Ablation: "with-without"}, "t", map[string][]evalRun{"with": run, "without": run})
	if err != nil || len(got) != 1 || got["full"] == nil {
		t.Errorf("without must be dropped: %v %v", got, err)
	}
	got, err = canonicalArms(invocation{Role: roleRouted, Ablation: "with-without"}, "t", map[string][]evalRun{"with": run, "without": run})
	if err != nil || got["routed"] == nil || got["without"] == nil || len(got) != 2 {
		t.Fatalf("%v %v", got, err)
	}
}

func abCasesCopy(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "evals", "ab-impact", "cases")
	if err := copyFiles(abCases, dir, nil); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestOracleHashGuardsWhatMayBeReused(t *testing.T) {
	cases, source := abCasesCopy(t), t.TempDir()
	if err := writeOracles(source, cases, caseLabels); err != nil {
		t.Fatal(err)
	}
	reusable, changed, err := reusableCases(cases, caseLabels, source)
	if err != nil || len(reusable) != len(caseLabels) || len(changed) != 0 {
		t.Fatalf("untouched cases: %v %v %v", reusable, changed, err)
	}
	grader := filepath.Join(cases, t2, "graders")
	entries, _ := os.ReadDir(grader)
	if len(entries) == 0 {
		t.Fatal("the case has no graders to change")
	}
	if err := os.WriteFile(filepath.Join(grader, entries[0].Name()), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reusable, changed, err = reusableCases(cases, caseLabels, source)
	if err != nil || reusable[t2] || !reusable[t1] || !reusable[t4] || strings.Join(changed, ",") != t2 {
		t.Fatalf("a changed grader must not be reused: %v %v %v", reusable, changed, err)
	}
}

func TestReuseFailsWithThePathWhenTheSourceIsMissing(t *testing.T) {
	cases := abCasesCopy(t)
	missing := filepath.Join(t.TempDir(), "gone")
	if _, _, err := reusableCases(cases, caseLabels, missing); err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing directory: %v", err)
	}
	bare := t.TempDir()
	if _, _, err := reusableCases(cases, caseLabels, bare); err == nil || !strings.Contains(err.Error(), filepath.Join(bare, oraclesFile)) && !strings.Contains(err.Error(), bare) || !strings.Contains(err.Error(), "scripts oracles") {
		t.Fatalf("source without oracles.json: %v", err)
	}
	if _, err := importRound(bare, t.TempDir(), 1, []string{t1}); err == nil || !strings.Contains(err.Error(), bare) {
		t.Fatalf("source without the round: %v", err)
	}
}

func TestOraclesSubcommandBackfillsASource(t *testing.T) {
	repo := filepath.Dir(filepath.Dir(filepath.Dir(abCasesCopy(t))))
	source := t.TempDir()
	if err := backfillOracles(abOptions{repo: repo, out: source}); err != nil {
		t.Fatal(err)
	}
	hashes, err := readOracles(source)
	if err != nil || len(hashes) != len(caseLabels) || hashes[t1] == "" || len(hashes[t1]) != 64 {
		t.Fatalf("%v %v", hashes, err)
	}
	if err := backfillOracles(abOptions{repo: repo}); err == nil || !strings.Contains(err.Error(), "-out") {
		t.Fatalf("oracles needs -out: %v", err)
	}
}

func TestThreeArmFlagsNeedTheBaseline(t *testing.T) {
	for _, args := range [][]string{{"-reuse-from", "x"}, {"-skip-without"}, {"-baseline-plugin", filepath.Join(t.TempDir(), "gone")}} {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("%v must be refused", args)
		}
	}
	o, err := parseOptions([]string{"-baseline-plugin", t.TempDir()})
	if err != nil || o.maxCostUSD != 50 || o.limitUSD() != 45 {
		t.Fatalf("three-arm cap is US$ 50 and stops at 45: %+v %v", o, err)
	}
	o, err = parseOptions([]string{"-baseline-plugin", t.TempDir(), "-max-cost-usd", "20"})
	if err != nil || o.maxCostUSD != 20 || o.limitUSD() != 15 {
		t.Fatalf("explicit cap: %+v %v", o, err)
	}
	if o, _ := parseOptions(nil); o.maxCostUSD != 8 || o.limitUSD() != 8 {
		t.Fatalf("the CLI alone keeps its cap: %+v", o)
	}
	if err := runRounds(abOptions{runs: 1, baseline: "x", maxCostUSD: 6}, io.Discard, nil); err == nil || !strings.Contains(err.Error(), "6.50") {
		t.Fatalf("a three-arm cap below the reserve plus the margin is refused before spending: %v", err)
	}
}

// abKeptRun builds the directory the CLI keeps with --keep-temp, with the trace of one synthetic run.
func abKeptRun(t *testing.T, name string, lines ...string) string {
	t.Helper()
	run := t.TempDir()
	if err := copyFiles(filepath.Join(abCases, name, "fixtures"), filepath.Join(run, "sealed", "home", "cwd"), nil); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(run, "out", "trace.jsonl")
	_ = os.MkdirAll(filepath.Dir(trace), 0o755)
	if err := os.WriteFile(trace, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	return trace
}

func abSourceRounds(t *testing.T, source string, rounds int, names ...string) {
	t.Helper()
	for round := 1; round <= rounds; round++ {
		result := evalResult{CostUSD: 4}
		for _, name := range names {
			arms := map[string][]evalRun{}
			for _, arm := range []string{"with", "without"} {
				id := runID(name, arm, round)
				if err := copyFiles(filepath.Join(abCases, name, "fixtures"), filepath.Join(source, "workspaces", id), nil); err != nil {
					t.Fatal(err)
				}
				trace := filepath.Join(source, "traces", id+".jsonl")
				_ = os.MkdirAll(filepath.Dir(trace), 0o755)
				if err := os.WriteFile(trace, []byte(abResultLine("feito "+arm)), 0o644); err != nil {
					t.Fatal(err)
				}
				arms[arm] = []evalRun{{CostUSD: 1, Turns: 2, TracePath: trace}}
			}
			result.Cases = append(result.Cases, evalCase{Name: name, Arms: arms})
		}
		raw, _ := json.Marshal(result)
		if err := os.MkdirAll(roundDir(source, round), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(roundDir(source, round), "result.json"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeCLI answers the three calls of a round without a model: T2 is fresh, T1 and T4 only need the routed arm.
func fakeCLI(t *testing.T, calls *[]invocation, lock *sync.Mutex) invoker {
	t.Helper()
	return func(call invocation, dir string, _ float64) error {
		lock.Lock()
		*calls = append(*calls, call)
		lock.Unlock()
		result := evalResult{ClaudeVersion: "fake", CostUSD: 0.5}
		for _, name := range call.Cases {
			plugin := "with"
			if call.Ablation == "none" {
				plugin = "solo" // the real name under --ablation none is unverified
			}
			trace := abKeptRun(t, name, abTextLine("Triagem: COMPLETO"), abAgentLine("builder", "x"), abAgentLine("reviewer", "y"), abResultLine("verificado e revisado"))
			arms := map[string][]evalRun{plugin: {{CostUSD: 0.2, DurationSeconds: 30, TracePath: trace}}}
			if call.Ablation != "none" {
				arms["without"] = []evalRun{{CostUSD: 0.1, TracePath: abKeptRun(t, name, abResultLine("feito"))}}
			}
			result.Cases = append(result.Cases, evalCase{Name: name, Arms: arms})
		}
		raw, _ := json.Marshal(result)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "result.json"), raw, 0o644)
	}
}

// A whole three-arm run without a model: 5 rounds, T1 and T4 imported (20 executions), T2 in the three arms.
func TestThreeArmRunImportsAndScoresWithoutAModel(t *testing.T) {
	abNeed(t, t1)
	abNeed(t, t2)
	source, out := t.TempDir(), t.TempDir()
	abSourceRounds(t, source, 5, t1, t4)
	if err := writeOracles(source, abCases, []string{t1, t4}); err != nil {
		t.Fatal(err)
	}
	o := abOptions{repo: "../../..", out: out, runs: 5, jobs: 1, maxCostUSD: 50, baseline: "baseline", reuseFrom: source, cases: strings.Join([]string{t1, t2, t4}, ",")}
	reusable, changed, err := reusableCases(abCases, o.caseNames(), source)
	if err != nil || len(reusable) != 2 || len(changed) != 0 {
		t.Fatalf("%v %v %v", reusable, changed, err)
	}
	calls, lock := []invocation{}, &sync.Mutex{}
	call := fakeCLI(t, &calls, lock)
	err = runRounds(o, io.Discard, func(dir string, budget float64) error {
		round, err := roundOf(dir)
		if err != nil {
			return err
		}
		return runPlanned(planRound(planInput{Cases: o.caseNames(), Reusable: reusable, Baseline: true}), o, round, dir, budget, call)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 15 {
		t.Fatalf("5 rounds x (routed, full, routed-only) = 15 calls, got %d", len(calls))
	}
	rounds, err := readRounds(out)
	if err != nil || len(rounds) != 5 {
		t.Fatalf("%d rounds, %v", len(rounds), err)
	}
	arms := map[string]int{}
	for _, round := range rounds {
		if round.CostUSD != 1.5 { // routed 0.5 + full 0.5 + routed-only 0.5; the imported US$ 4 was paid in the source
			t.Fatalf("round cost = %v", round.CostUSD)
		}
		for _, found := range round.Cases {
			for arm, runs := range found.Arms {
				arms[found.Name+"|"+arm] += len(runs)
			}
		}
	}
	imported := arms[t1+"|full"] + arms[t1+"|without"] + arms[t4+"|full"] + arms[t4+"|without"]
	if imported != 20 || arms[t1+"|routed"] != 5 || arms[t4+"|routed"] != 5 || arms[t2+"|routed"] != 5 || arms[t2+"|full"] != 5 || arms[t2+"|without"] != 5 {
		t.Fatalf("arms = %v", arms)
	}
	if !exists(filepath.Join(out, "workspaces", runID(t1, "full", 5))) || !exists(filepath.Join(out, "traces", runID(t4, "without", 3)+".jsonl")) {
		t.Fatal("imported workspaces and traces must sit under the new ids")
	}
	for round := 2; round <= 5; round++ { // scoring grades every run: one round is enough to see the report
		_ = os.RemoveAll(roundDir(out, round))
	}
	report, scores, err := scoreResult(abCases, out, hostRunner, judgeOptions{})
	if err != nil || len(scores) != 9 {
		t.Fatalf("%d scores, %v", len(scores), err)
	}
	for _, want := range []string{"Rota", "completo", "## Triagem (braço routed)", "| T2 | routed |", "| T1 | full |"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestSkipWithoutReachesTheCLICall(t *testing.T) {
	o := abOptions{repo: "../../..", out: t.TempDir(), runs: 1, jobs: 1, maxCostUSD: 50, baseline: "b", cases: t2, skipWithout: true}
	calls, lock := []invocation{}, &sync.Mutex{}
	dir := roundDir(o.out, 1)
	if err := runPlanned(planRound(planInput{Cases: o.caseNames(), Baseline: true, SkipWithout: true}), o, 1, dir, 40, fakeCLI(t, &calls, lock)); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0].Ablation != "with-without" || calls[1].Ablation != "none" || !calls[1].Baseline {
		t.Fatalf("calls = %+v", calls)
	}
	args := strings.Join(evalArgs(o, "staged", dir, calls[1].Ablation, 12.5), " ")
	if !strings.Contains(args, "--ablation none") || !strings.Contains(args, "--max-cost-usd 12.50") {
		t.Fatal(args)
	}
	result, err := readResult(dir)
	if err != nil || len(result.Cases[0].Arms) != 3 {
		t.Fatalf("routed, without and full: %+v %v", result, err)
	}
}

// The routed arm is judged against without and against full, each pair in both orders; the second judge re-reads a sample.
func TestRoutedArmIsPairedWithBothRivals(t *testing.T) {
	out := t.TempDir()
	scores := abScoredArms(t, out, t1, "routed", "full", "without")
	calls, lock := []judgeRequest{}, &sync.Mutex{}
	likesRouted := func(request judgeRequest) (judgeAnswer, error) {
		lock.Lock()
		calls = append(calls, request)
		lock.Unlock()
		answer := `{"correcao":4,"completude":4,"diff":4,"testes":4,"relato":4,"motivo":"ok"}`
		if first, _, pair := strings.Cut(request.Prompt, "## Entrega B"); pair {
			winner := "B"
			if strings.Contains(first, "changed by routed\n") {
				winner = "A"
			}
			answer = fmt.Sprintf(`{"vencedor":%q,"motivo":"melhor"}`, winner)
		}
		return judgeAnswer{Key: request.key(), CostUSD: 0.01, Answer: json.RawMessage(answer)}, nil
	}
	data, err := judgeQuality(abCases, out, scores, judgeOptions{Model: "judge", CheckModel: "second", Sample: 2, Ask: likesRouted})
	if err != nil {
		t.Fatal(err)
	}
	// 6 rubrics, 2 rounds x 2 rivals = 4 pairs in both orders (8 calls), 2 second opinions.
	if len(data.Runs) != 6 || len(data.Pairs) != 4 || len(calls) != 16 {
		t.Fatalf("runs=%d pairs=%d calls=%d", len(data.Runs), len(data.Pairs), len(calls))
	}
	rivals := map[string]int{}
	for _, pair := range data.Pairs {
		rivals[pair.Subject+"×"+pair.Rival]++
		if pair.Winner != "routed" || pair.Swapped != "routed" {
			t.Errorf("%+v", pair)
		}
	}
	if rivals["routed×without"] != 2 || rivals["routed×full"] != 2 {
		t.Fatalf("rivals = %v", rivals)
	}
	report := renderQuality(scores, data)
	for _, want := range []string{": routed × full", ": routed × without"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

// -routed-only is how the R4 case (T8, card 440) runs alone: one call, the branch plugin, no full and no without arm.
func TestRoutedOnlyPlansOneCallAndExcludesTheBaselineFlags(t *testing.T) {
	plan := planRound(planInput{Cases: []string{t2}, RoutedOnly: true})
	want := []invocation{{Name: "routed-only", Role: roleRoutedOnly, Ablation: "none", Cases: []string{t2}}}
	if fmt.Sprint(plan.Invocations) != fmt.Sprint(want) || len(plan.Imported) != 0 {
		t.Fatalf("%+v", plan)
	}
	for _, args := range [][]string{{"-routed-only", "-max-cost-usd", "4.5", "-baseline-plugin", t.TempDir()}, {"-routed-only", "-max-cost-usd", "4.5", "-reuse-from", "x"}, {"-routed-only", "-max-cost-usd", "4.5", "-skip-without"}} {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("%v must be refused", args)
		}
	}
	if _, err := parseOptions([]string{"-routed-only"}); err == nil || !strings.Contains(err.Error(), "-max-cost-usd") {
		t.Errorf("-routed-only without an explicit -max-cost-usd must be refused, got %v", err)
	}
	o, err := parseOptions([]string{"-routed-only", "-max-cost-usd", "4.5"})
	if err != nil || !o.routedOnly || o.baseline != "" || o.limitUSD() != 4.5 {
		t.Fatalf("%+v %v", o, err)
	}
}

// One call, one arm: the round is scored and reported with the routing section, and no pair is judged.
func TestRoutedOnlyRoundIsScoredWithoutAModel(t *testing.T) {
	abNeed(t, t2)
	o := abOptions{repo: "../../..", out: t.TempDir(), runs: 1, jobs: 1, maxCostUSD: 4.5, cases: t2, routedOnly: true}
	calls, lock := []invocation{}, &sync.Mutex{}
	err := runRounds(o, io.Discard, func(dir string, budget float64) error {
		if budget != 3 { // US$ 4.5 minus the US$ 1.5 kept for the judge: the call may spend up to US$ 3
			t.Errorf("budget of the CLI call = %v, want 3", budget)
		}
		return runPlanned(planRound(planInput{Cases: o.caseNames(), RoutedOnly: true}), o, 1, dir, budget, fakeCLI(t, &calls, lock))
	})
	if err != nil || len(calls) != 1 || calls[0].Ablation != "none" || calls[0].Baseline {
		t.Fatalf("%v %+v", err, calls)
	}
	report, scores, err := scoreResult(abCases, o.out, hostRunner, judgeOptions{})
	if err != nil || len(scores) != 1 || scores[0].Arm != "routed" {
		t.Fatalf("%d scores, %v", len(scores), err)
	}
	if !strings.Contains(report, "## Triagem (braço routed)") || strings.Contains(report, "| T2 | full |") || strings.Contains(report, "| T2 | without |") {
		t.Errorf("one arm only:\n%s", report)
	}
}
