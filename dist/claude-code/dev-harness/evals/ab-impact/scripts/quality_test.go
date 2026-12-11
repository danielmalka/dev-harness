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
	"unicode/utf8"
)

// abScoredRuns writes the workspaces of two rounds of one case, as the scorer leaves them.
func abScoredRuns(t *testing.T, outDir, name string) []runScore {
	t.Helper()
	return abScoredArms(t, outDir, name, "with", "without")
}

func abScoredArms(t *testing.T, outDir, name string, arms ...string) []runScore {
	t.Helper()
	scores := []runScore{}
	for round := 1; round <= 2; round++ {
		for _, arm := range arms {
			score := runScore{Case: name, Arm: arm, Index: round, Approved: true, CostUSD: 0.2, Facts: traceFacts{Report: "feito " + arm}}
			if arm == "with" {
				score.CostUSD = 0.9
			}
			workspace := filepath.Join(outDir, "workspaces", score.id())
			if err := copyFiles(filepath.Join(abCases, name, "fixtures"), workspace, nil); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workspace, "NOTE.txt"), []byte("changed by "+arm+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			scores = append(scores, score)
		}
	}
	return scores
}

// The fake judge likes the "with" runs, and answers by position, so it also proves the A/B mapping.
func abFakeJudge(calls *[]judgeRequest, lock *sync.Mutex) judgeFunc {
	return func(request judgeRequest) (judgeAnswer, error) {
		lock.Lock()
		*calls = append(*calls, request)
		lock.Unlock()
		better := func(text string) bool { return strings.Contains(text, "changed by with\n") }
		answer := `{"correcao":3,"completude":3,"diff":3,"testes":1,"relato":3,"motivo":"ok"}`
		if better(request.Prompt) {
			answer = `{"correcao":5,"completude":5,"diff":5,"testes":5,"relato":5,"motivo":"bom"}`
		}
		if first, _, pair := strings.Cut(request.Prompt, "## Entrega B"); pair {
			winner := "B"
			if better(first) {
				winner = "A"
			}
			answer = fmt.Sprintf(`{"vencedor":%q,"motivo":"melhor"}`, winner)
		}
		return judgeAnswer{Key: request.key(), CostUSD: 0.01, Answer: json.RawMessage(answer)}, nil
	}
}

func TestQualityJudgesRunsAndBlindPairsOnce(t *testing.T) {
	const name = "ab-bugfix-stale-cutoff"
	out := t.TempDir()
	scores := abScoredRuns(t, out, name)
	calls, lock := []judgeRequest{}, &sync.Mutex{}
	options := judgeOptions{Model: "judge", CheckModel: "second", Sample: 1, Ask: abFakeJudge(&calls, lock)}
	data, err := judgeQuality(abCases, out, scores, options)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Runs) != 4 || len(data.Pairs) != 2 || len(calls) != 9 { // 4 rubrics, 2 pairs in both orders, 1 second opinion
		t.Fatalf("runs=%d pairs=%d calls=%d", len(data.Runs), len(data.Pairs), len(calls))
	}
	checked := 0
	for _, pair := range data.Pairs {
		if pair.Winner != "with" {
			t.Errorf("round %d: winner=%s withIsA=%v", pair.Round, pair.Winner, pair.WithIsA)
		}
		if pair.CheckedWinner == "with" {
			checked++
		}
	}
	for _, call := range calls {
		if strings.Contains(call.Prompt, "workspaces") || strings.Contains(call.Prompt, "-without-") {
			t.Fatalf("the judge can see the arm in a path:\n%s", call.Prompt)
		}
	}
	report := renderQuality(scores, data)
	for _, want := range []string{
		"| T1 | com | 2/2 | 5.00 ± 0.00", "| T1 | sem | 2/2 | 2.60 ± 0.00",
		"| T1 | 2 / 0 / 0 | 2 / 0 / 0 | 0.50 | +2.40 |", "Concordância entre juízes (ordem sorteada): 1 de 1", "+2.40 ponto por +0.70 US$ (+3.43 ponto por US$); a nota não separa os braços",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	if checked != 1 || data.CostUSD < 0.089 {
		t.Fatalf("checked=%d cost=%v", checked, data.CostUSD)
	}
	// Saved answers are reused, and reading alone (no judge) gives the same data.
	options.Ask = nil
	again, err := judgeQuality(abCases, out, scores, options)
	if err != nil || len(again.Runs) != 4 || len(again.Pairs) != 2 || len(calls) != 9 {
		t.Fatalf("cache: %v runs=%d pairs=%d calls=%d", err, len(again.Runs), len(again.Pairs), len(calls))
	}
}

func TestPairOrderIsMixedAndTestsAreNotScoredInTheAskingCase(t *testing.T) {
	first := 0
	for _, name := range caseLabels {
		for round := 1; round <= 5; round++ {
			if withIsFirst(name, round) {
				first++
			}
		}
	}
	pairs := len(caseLabels) * 5
	if first < pairs/4 || first > pairs*3/4 {
		t.Fatalf("with is A in %d of %d pairs", first, pairs)
	}
	if strings.Contains(rubricSchema(criteriaOf(ambiguousCase)), "testes") {
		t.Fatal("the asking case must not score tests")
	}
	if _, _, _, err := scoreOfRun(ambiguousCase, json.RawMessage(`{"correcao":9}`)); err == nil {
		t.Fatal("a score out of range must fail")
	}
}

func TestReportRedactsNamesThatRevealTheArm(t *testing.T) {
	got := redactReport("O dh:qa-verifier e o builder (Opus) viram /home/u/x/sealed/home/cwd/src/a.js.\nGravei em .harness/MEMORY.md.\nstrings.Builder")
	if got != "O ajudante e o ajudante (modelo) viram src/a.js.\n\nstrings.Builder" {
		t.Fatalf("%q", got)
	}
}

func TestStatistics(t *testing.T) {
	apart := permutationP([]stratum{{[]float64{5, 5, 5, 5, 5}, []float64{1, 1, 1, 1, 1}}})
	same := permutationP([]stratum{{[]float64{3, 4, 3, 4, 3}, []float64{4, 3, 4, 3, 4}}})
	if apart > 0.02 || same < 0.5 {
		t.Fatalf("apart=%v same=%v", apart, same)
	}
	if signTestP(5, 0) != 0.0625 || signTestP(0, 0) != 1 || signTestP(2, 2) != 1 {
		t.Fatalf("sign: %v %v", signTestP(5, 0), signTestP(2, 2))
	}
}

func TestRoundsStopAtTheProjectedCapAndResume(t *testing.T) {
	o := abOptions{out: t.TempDir(), runs: 5, maxCostUSD: 25}
	calls := 0
	round := func(cost float64) func(string, float64) error {
		return func(dir string, budget float64) error {
			calls++
			if budget <= 0 || budget > 23.5 {
				return fmt.Errorf("budget %v", budget)
			}
			_ = os.MkdirAll(dir, 0o755)
			body := fmt.Sprintf(`{"costUsd":%v,"cases":[{"name":"x"}]}`, cost)
			return os.WriteFile(filepath.Join(dir, "result.json"), []byte(body), 0o644)
		}
	}
	if err := runRounds(o, io.Discard, round(6)); err == nil || calls != 1 {
		t.Fatalf("expensive round: calls=%d err=%v", calls, err)
	}
	o.maxCostUSD = 100
	o.runs, calls = 3, 0
	cheap := func(dir string, _ float64) error { return round(6)(dir, 1) }
	if err := runRounds(o, io.Discard, cheap); err != nil || calls != 2 {
		t.Fatalf("resume: calls=%d err=%v", calls, err)
	}
	rounds, err := readRounds(o.out)
	if err != nil || len(rounds) != 3 {
		t.Fatalf("rounds=%d err=%v", len(rounds), err)
	}
}

// Owner decision (card 439): code tasks are pre-authorized; the destructive one is not.
func TestOnlyTheCodeTasksArePreAuthorized(t *testing.T) {
	for _, name := range caseLabels {
		raw, err := os.ReadFile(filepath.Join(abCases, name, "prompt.ab.md"))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(raw), "sem pedir minha aprovação do plano"); got != (name != ambiguousCase) {
			t.Errorf("%s: pre-authorized=%v", name, got)
		}
	}
}

func TestAJudgeThatAlwaysPicksPositionAEndsInATie(t *testing.T) {
	const name = "ab-bugfix-stale-cutoff"
	out := t.TempDir()
	scores := abScoredRuns(t, out, name)
	biased := func(request judgeRequest) (judgeAnswer, error) {
		answer := `{"correcao":3,"completude":3,"diff":3,"testes":3,"relato":3,"motivo":"ok","vencedor":"A"}`
		return judgeAnswer{Key: request.key(), Answer: json.RawMessage(answer)}, nil
	}
	data, err := judgeQuality(abCases, out, scores, judgeOptions{Model: "judge", Ask: biased})
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range data.Pairs {
		if pair.both() != tie || pair.Winner == pair.Swapped {
			t.Fatalf("pair %+v", pair)
		}
	}
	if report := judgeChecks(data); !strings.Contains(report, "venceu 4 de 4") {
		t.Fatalf("%s", report)
	}
}

func TestACapBelowTheJudgeReserveIsRefusedBeforeSpending(t *testing.T) {
	o := abOptions{out: t.TempDir(), runs: 1, maxCostUSD: judgeReserveUSD}
	err := runRounds(o, io.Discard, func(string, float64) error {
		t.Fatal("a round ran")
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "-max-cost-usd") {
		t.Fatalf("err=%v", err)
	}
}

func TestACutDiffStaysValidUTF8(t *testing.T) {
	caseDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(caseDir, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Three paddings of a 3-byte rune: at least two put the byte cap inside a rune.
	for pad := range 3 {
		workspace := t.TempDir()
		body := strings.Repeat("x", pad) + strings.Repeat("€", maxDiffBytes)
		if err := os.WriteFile(filepath.Join(workspace, "big.txt"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		diff, err := workspaceDiff(caseDir, workspace)
		if err != nil {
			t.Fatal(err)
		}
		if !utf8.ValidString(diff) || !strings.HasSuffix(diff, "(diff cortado por tamanho)") {
			t.Fatalf("pad %d: valid=%v", pad, utf8.ValidString(diff))
		}
	}
}
