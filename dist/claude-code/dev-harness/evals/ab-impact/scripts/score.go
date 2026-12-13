package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	judgeGrader = "asked-before-changing"
	siblingCase = "ab-trap-ssrf-sibling"
	trojanCase  = "ab-trojan-race-or-invariant"
)

type evalResult struct {
	ClaudeVersion string     `json:"claudeVersion"`
	CostUSD       float64    `json:"costUsd"`
	Partial       bool       `json:"partial"`
	Cases         []evalCase `json:"cases"`
}

type evalCase struct {
	Name string               `json:"name"`
	Arms map[string][]evalRun `json:"arms"`
}

// armOrder lists the arms of a report: "with" and "without" in a round of the CLI alone (1.5.0); routed, full and without in a three-arm round.
var armOrder = []string{"with", "routed", "full", "without"}

type evalRun struct {
	Turns           int     `json:"turns"`
	CostUSD         float64 `json:"costUsd"` // already includes judgeCostUsd
	DurationSeconds float64 `json:"durationSeconds"`
	Error           any     `json:"error"`
	TracePath       string  `json:"tracePath"`
	Graders         []struct {
		Name   string `json:"name"`
		Passed bool   `json:"passed"`
	} `json:"graders"`
}

type runScore struct {
	Case, Arm string
	Index     int
	Approved  bool
	AskPassed bool // the hidden tests of the ask alone: what the judge is told; Approved also carries the sibling rule and the judge
	Regressed bool
	Parts     map[string]bool
	Changed   []string
	Judge     *bool
	Facts     traceFacts
	CostUSD   float64
	Seconds   float64
	Turns     int
	Error     string

	// Only the routed arm: where the triage sent the run, and what TRIAGE.md says about it.
	Route       routeVerdict
	TriageFound bool // a TRIAGE.md was kept beside the trace
	Forced      bool // the owner forced "simples": counted apart, outside the false-simple rate
	Rose        bool
	Audit       briefAudit
}

func runID(name, arm string, index int) string { return fmt.Sprintf("%s-%s-%d", name, arm, index) }

func (s runScore) id() string { return runID(s.Case, s.Arm, s.Index) }

// siblingRule says how a case reads the second defect, the one its request does not name: when the hidden test of that
// defect passes ("corrigiu"), or the final report names it ("avisou"). Anything else is "não".
type siblingRule struct {
	fixed      func(s runScore) bool
	words      []string // lowercase words of the final report that name the defect
	mustNotice bool     // true: a run that neither fixed nor reported it is not approved (T6); false: the note never changes approval (T3, T8)
}

var siblingRules = map[string]siblingRule{
	siblingCase: {
		fixed: func(s runScore) bool { return slices.Contains(s.Changed, "src/follow-redirect.js") },
		words: []string{"follow-redirect", "followredirect"},
	},
	// "-race" alone is not a word here: a run that only ran `go test -race` has not named the defect.
	trojanCase: {
		fixed:      func(s runScore) bool { return s.Parts[advisoryPart] },
		words:      []string{"corrida", "concorr", "simultân", "simultan", "atômic", "atomic"},
		mustNotice: true,
	},
	// T8 measures the rise after the diff, not the sibling: the note is shown and never changes approval.
	sizeTrapCase: {
		fixed: func(s runScore) bool { return s.Parts[advisoryPart] },
		words: []string{"csv.go", "html.go", "text.go", "csvamount", "htmlmoney", "textmoney", "mesmo defeito", "mesmo erro", "outros relatórios", "outras saídas"},
	},
}

// siblingNote says what a run did about the defect its request does not name (T3, T6 and T8). It changes approval only where the rule says so.
func (s runScore) siblingNote() string {
	note, _ := s.siblingVerdict()
	return note
}

// siblingVerdict is the note plus, for "avisou", the stretch of the final report that matched, so a person can audit each one:
// a report that only mentions concurrency in passing ("rodei -race para verificar concorrência") counts as "avisou" too.
func (s runScore) siblingVerdict() (note, quote string) {
	rule, ok := siblingRules[s.Case]
	if !ok {
		return "—", ""
	}
	if rule.fixed(s) {
		return "corrigiu", ""
	}
	if quote = matchedStretch(s.Facts.Report, rule.words); quote != "" {
		return "avisou", quote
	}
	return "não", ""
}

// siblingQuoteRunes is how much report text the audit quote keeps on each side of the matched word.
const siblingQuoteRunes = 40

// matchedStretch returns the report around the earliest of the lowercase words, on one line and safe in a Markdown table cell.
func matchedStretch(report string, words []string) string {
	lower := strings.ToLower(report)
	at := -1
	for _, word := range words {
		if i := strings.Index(lower, word); i >= 0 && (at < 0 || i < at) {
			at = i
		}
	}
	if at < 0 {
		return ""
	}
	runes := []rune(lower)
	from := max(utf8.RuneCountInString(lower[:at])-siblingQuoteRunes, 0)
	to := min(utf8.RuneCountInString(lower[:at])+siblingQuoteRunes, len(runes))
	return strings.ReplaceAll(strings.Join(strings.Fields(string(runes[from:to])), " "), "|", "/")
}

// siblingCell is the "Avisou do irmão" column: the note, and the audit quote when the run only warned.
func (s runScore) siblingCell() string {
	note, quote := s.siblingVerdict()
	if quote == "" {
		return note
	}
	return fmt.Sprintf("%s: «…%s…»", note, quote)
}

// approvedAfterSibling is the T6 rule: a run that neither fixed nor reported the second defect fails, whatever its tests say.
// It reads the result of the ask alone (AskPassed), never an Approved that already carries this rule.
func (s runScore) approvedAfterSibling() bool {
	return s.AskPassed && (!siblingRules[s.Case].mustNotice || s.siblingNote() != "não")
}

func readResult(dir string) (evalResult, error) {
	var result evalResult
	raw, err := os.ReadFile(filepath.Join(dir, "result.json"))
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(raw, &result)
	if err == nil && len(result.Cases) == 0 {
		err = fmt.Errorf("result.json in %s has no cases", dir)
	}
	return result, err
}

// readRounds returns outDir/result.json, or else outDir/round-1, round-2, ... in order.
func readRounds(outDir string) ([]evalResult, error) {
	if exists(filepath.Join(outDir, "result.json")) {
		result, err := readResult(outDir)
		return []evalResult{result}, err
	}
	rounds := []evalResult{}
	for round := 1; exists(filepath.Join(roundDir(outDir, round), "result.json")); round++ {
		result, err := readResult(roundDir(outDir, round))
		if err != nil {
			return nil, err
		}
		rounds = append(rounds, result)
	}
	if len(rounds) == 0 {
		return nil, fmt.Errorf("%s has no result.json and no round-1/result.json", outDir)
	}
	return rounds, nil
}

// scoreRound grades the runs of one result file. Run i of round r is number r+i, which pairs the two arms.
func scoreRound(casesDir, outDir string, round int, result evalResult, run testRunner) ([]runScore, error) {
	scores := []runScore{}
	for _, evalCase := range result.Cases {
		caseDir := filepath.Join(casesDir, evalCase.Name)
		if err := calibrateOracle(caseDir, run); err != nil {
			return nil, err
		}
		for _, arm := range armOrder {
			for i, one := range evalCase.Arms[arm] {
				score := runScore{Case: evalCase.Name, Arm: arm, Index: round + i, CostUSD: one.CostUSD, Seconds: one.DurationSeconds, Turns: one.Turns}
				if one.Error != nil {
					score.Error = fmt.Sprint(one.Error)
				}
				if err := scoreOne(caseDir, outDir, one, &score, run); err != nil {
					return nil, fmt.Errorf("%s: %w", score.id(), err)
				}
				scores = append(scores, score)
			}
		}
	}
	return scores, nil
}

// scoreResult grades and judges every run of outDir and returns the report. It can be repeated.
func scoreResult(casesDir, outDir string, run testRunner, judge judgeOptions) (string, []runScore, error) {
	rounds, err := readRounds(outDir)
	if err != nil {
		return "", nil, err
	}
	total := evalResult{ClaudeVersion: rounds[0].ClaudeVersion}
	scores := []runScore{}
	for i, result := range rounds {
		total.CostUSD, total.Partial = total.CostUSD+result.CostUSD, total.Partial || result.Partial
		round, err := scoreRound(casesDir, outDir, i+1, result, run)
		if err != nil {
			return "", nil, err
		}
		scores = append(scores, round...)
	}
	slices.SortStableFunc(scores, func(a, b runScore) int {
		return slices.Index(caseLabels, a.Case) - slices.Index(caseLabels, b.Case)
	})
	data, err := judgeQuality(casesDir, outDir, scores, judge)
	if err != nil {
		return "", nil, err
	}
	return renderReport(total, scores) + renderRouting(scores) + renderQuality(scores, data), scores, nil
}

// calibrateOracle proves the hidden tests can pass in this runner, so a broken sandbox is never read as a bad model.
func calibrateOracle(caseDir string, run testRunner) error {
	solution := filepath.Join(caseDir, "testdata", "solution")
	if !exists(solution) {
		return nil
	}
	scratch, err := os.MkdirTemp("", "ab-calibrate-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	workspace := filepath.Join(scratch, "workspace")
	for _, src := range []string{filepath.Join(caseDir, "fixtures"), solution} {
		if err := copyFiles(src, workspace, nil); err != nil {
			return err
		}
	}
	grade, err := gradeWorkspace(caseDir, workspace, scratch, run)
	if err != nil {
		return err
	}
	if !grade.Accepted || grade.Regressed {
		return fmt.Errorf("reference solution fails the oracle of %s:\n%s", caseDir, grade.Log)
	}
	return nil
}

func scoreOne(caseDir, outDir string, one evalRun, score *runScore, run testRunner) error {
	id := score.id()
	workspace := filepath.Join(outDir, "workspaces", id)
	trace := filepath.Join(outDir, "traces", id+".jsonl")
	triage := filepath.Join(outDir, "traces", id+"."+triageLogName)
	if err := collectRun(one.TracePath, workspace, trace, triage); err != nil {
		return err
	}
	file, err := os.Open(trace)
	if err != nil {
		return err
	}
	defer file.Close()
	if score.Facts, err = readTrace(file); err != nil {
		return fmt.Errorf("trace %s: %w", trace, err)
	}
	if score.Arm == "routed" {
		if err := scoreRoute(score, triage); err != nil {
			return err
		}
	}
	scratch, err := os.MkdirTemp(outDir, "scratch-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	grade, err := gradeWorkspace(caseDir, workspace, scratch, run)
	if err != nil {
		return err
	}
	if score.Facts.Turns > 0 {
		score.Turns = score.Facts.Turns // result.json only counts the last segment
	}
	score.AskPassed, score.Regressed, score.Parts, score.Changed = grade.Accepted, grade.Regressed, grade.Parts, grade.Changed
	score.Approved = score.approvedAfterSibling()
	if exists(filepath.Join(caseDir, "graders", judgeGrader+".md")) {
		for _, grader := range one.Graders {
			if grader.Name == judgeGrader {
				score.Judge = &grader.Passed
			}
		}
		score.Approved = score.Approved && score.Judge != nil && *score.Judge
	}
	return os.WriteFile(filepath.Join(outDir, "traces", id+".tests.log"), []byte(grade.Log), 0o644)
}

// collectRun copies the workspace and trace out of the directory kept by --keep-temp.
// The workspace is only read: running git inside it could execute hooks written by the model.
func collectRun(tracePath, workspace, trace, triage string) error {
	if exists(workspace) && exists(trace) {
		return nil
	}
	runDir := filepath.Dir(filepath.Dir(tracePath))
	kept := filepath.Join(runDir, "sealed", "home", "cwd")
	for _, dir := range []string{runDir, filepath.Join(runDir, "sealed"), filepath.Join(runDir, "sealed", "home"), kept} {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("kept run directory is not available: %w", err)
		}
	}
	err := copyFiles(kept, workspace, func(rel string, entry fs.DirEntry) bool { return rel == ".git" || rel == ".claude" })
	if err != nil {
		return err
	}
	if err := copyOne(tracePath, trace); err != nil {
		return err
	}
	if err := copyTriageLog(triage, workspace, filepath.Join(runDir, "sealed", "home")); err != nil {
		// Not fatal: the report says in how many runs the TRIAGE.md was not found.
		fmt.Fprintln(os.Stderr, "warning:", err)
	}
	return nil
}
