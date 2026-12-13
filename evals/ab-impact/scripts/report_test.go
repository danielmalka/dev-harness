package main

import (
	"flag"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

var updateGolden = flag.Bool("update-golden", false, "rewrite testdata/*.golden.md")

// abRecordedTwoArmScores is a recorded 1.5.0 round: two cases, arms with/without, two rounds.
func abRecordedTwoArmScores(t *testing.T, out string) []runScore {
	t.Helper()
	scores := append(abScoredRuns(t, out, "ab-bugfix-stale-cutoff"), abScoredRuns(t, out, "ab-ambiguous-cleanup")...)
	for i := range scores {
		scores[i].Seconds, scores[i].Turns = 30+float64(i), 3+i
		scores[i].Facts.Verified, scores[i].Facts.Agents = i%2 == 0, []string{"dh:builder"}
		scores[i].Facts.Models = []string{"claude-sonnet-5-5"}
		if scores[i].Case == ambiguousCase {
			judged := scores[i].Arm == "with"
			scores[i].Judge = &judged
		}
	}
	return scores
}

// Reading a round recorded before the three arms must give the same two-arm report as before (card 440, S4).
func TestTwoArmReportIsUnchanged(t *testing.T) {
	out := t.TempDir()
	scores := abRecordedTwoArmScores(t, out)
	calls, lock := []judgeRequest{}, &sync.Mutex{}
	data, err := judgeQuality(abCases, out, scores, judgeOptions{Model: "judge", CheckModel: "second", Sample: 1, Ask: abFakeJudge(&calls, lock)})
	if err != nil {
		t.Fatal(err)
	}
	report := renderReport(evalResult{ClaudeVersion: "1.5.0", CostUSD: 4.2}, scores) + renderQuality(scores, data)
	golden := filepath.Join("testdata", "two-arm-report.golden.md")
	if *updateGolden {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if report != string(want) {
		t.Fatalf("the two-arm report changed:\n%s", report)
	}
}
