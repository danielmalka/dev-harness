package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// invoker makes one call of the CLI into dir with at most budgetUSD; main.go supplies the paid one, tests a fake.
type invoker func(call invocation, dir string, budgetUSD float64) error

// runPlanned runs a three-arm round: imports the reusable cases, makes each call (skipping the ones already on disk) and merges them into dir/result.json.
// Before every call it checks what is left of the budget and whether the last call came back partial; on a stop it merges what exists
// (the round is then partial), writes the reason to dir/stopped.txt and returns it.
func runPlanned(plan roundPlan, o abOptions, round int, dir string, budgetUSD float64, call invoker) error {
	imported, err := importRound(o.reuseFrom, o.out, round, plan.Imported)
	if err != nil {
		return err
	}
	results := map[string]evalResult{}
	spent, partial, stop := 0.0, "", ""
	for _, one := range plan.Invocations {
		sub := filepath.Join(dir, one.Name)
		if !exists(filepath.Join(sub, "result.json")) {
			if stop = stopReason(one, round, budgetUSD-spent, partial); stop != "" {
				break
			}
			if err := call(one, sub, budgetUSD-spent); err != nil {
				fmt.Fprintf(os.Stderr, "claude plugin eval (%s): %v\n", one.Name, err)
			}
		}
		result, err := readResult(sub)
		if err != nil {
			return fmt.Errorf("call %q of round %d left no result: %w", one.Name, round, err)
		}
		results[one.Name], spent = result, spent+result.CostUSD
		if result.Partial {
			partial = one.Name
		}
	}
	if err := mergeRound(plan, o.caseNames(), results, imported, dir); err != nil {
		return err
	}
	if stop == "" {
		return nil
	}
	if err := os.WriteFile(filepath.Join(dir, "stopped.txt"), []byte(stop+"\n"), 0o644); err != nil {
		return err
	}
	return errors.New(stop)
}

// stopReason says why the call must not start: nothing is left of the budget (the CLI would get a zero or negative --max-cost-usd) or the call before it hit its own cap.
func stopReason(next invocation, round int, remainingUSD float64, partial string) string {
	switch {
	case partial != "":
		return fmt.Sprintf("round %d stopped before call %q: call %q came back partial", round, next.Name, partial)
	case remainingUSD <= 0:
		return fmt.Sprintf("round %d stopped before call %q: US$ %.2f left of the budget", round, next.Name, remainingUSD)
	}
	return ""
}

// mergeRound writes dir/result.json with the arms renamed to routed, full and without. Imported runs keep their own cost but are not in the round's CostUSD: they were paid in the source.
// A call with no result in results (the round stopped before it) leaves the round partial. Arms the CLI did not return as asked are an error and nothing is written.
func mergeRound(plan roundPlan, names []string, results map[string]evalResult, imported []evalCase, dir string) error {
	merged := evalResult{}
	arms := map[string]map[string][]evalRun{}
	for _, one := range plan.Invocations {
		result, ok := results[one.Name]
		if !ok {
			merged.Partial = true
			continue
		}
		merged.CostUSD, merged.Partial, merged.ClaudeVersion = merged.CostUSD+result.CostUSD, merged.Partial || result.Partial, result.ClaudeVersion
		for _, found := range result.Cases {
			renamed, err := canonicalArms(one, found.Name, found.Arms)
			if err != nil {
				return err
			}
			if arms[found.Name] == nil {
				arms[found.Name] = map[string][]evalRun{}
			}
			for arm, runs := range renamed {
				arms[found.Name][arm] = append(arms[found.Name][arm], runs...)
			}
		}
	}
	for _, found := range imported {
		if arms[found.Name] == nil {
			arms[found.Name] = map[string][]evalRun{}
		}
		for arm, runs := range found.Arms {
			arms[found.Name][arm] = runs
		}
	}
	for _, name := range names {
		if len(arms[name]) > 0 {
			merged.Cases = append(merged.Cases, evalCase{Name: name, Arms: arms[name]})
		}
	}
	raw, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "result.json"), raw, 0o644)
}

// importRound brings the full and without runs of round N of source into out under their new ids. Where the source named its plugin arm "with" (the CLI alone, 1.5.0), that arm is the full one.
func importRound(source, out string, round int, names []string) ([]evalCase, error) {
	if len(names) == 0 {
		return nil, nil
	}
	result, err := readResult(roundDir(source, round))
	if err != nil {
		return nil, fmt.Errorf("-reuse-from %s has no round %d to reuse: %w", source, round, err)
	}
	imported := []evalCase{}
	for _, name := range names {
		found, err := importCase(result, name, source, out, round)
		if err != nil {
			return nil, err
		}
		imported = append(imported, found)
	}
	return imported, nil
}

func importCase(result evalResult, name, source, out string, round int) (evalCase, error) {
	for _, found := range result.Cases {
		if found.Name != name {
			continue
		}
		plugin := "full"
		if _, ok := found.Arms[plugin]; !ok {
			plugin = "with"
		}
		picked := evalCase{Name: name, Arms: map[string][]evalRun{}}
		for from, to := range map[string]string{plugin: "full", "without": "without"} {
			picked.Arms[to] = found.Arms[from]
			if len(found.Arms[from]) == 0 {
				return evalCase{}, fmt.Errorf("-reuse-from %s: case %s of round %d has no %q runs", source, name, round, from)
			}
			if err := copyRunFiles(source, out, name, from, to, round, len(found.Arms[from])); err != nil {
				return evalCase{}, err
			}
		}
		return picked, nil
	}
	return evalCase{}, fmt.Errorf("-reuse-from %s: round %d has no case %s although oracles.json lists it", source, round, name)
}

// copyRunFiles copies the scored workspace and the trace (and TRIAGE.md, when kept) of each run to the new id.
func copyRunFiles(source, out, name, from, to string, round, runs int) error {
	for i := 0; i < runs; i++ {
		oldID, newID := runID(name, from, round+i), runID(name, to, round+i)
		workspace := filepath.Join(source, "workspaces", oldID)
		if !exists(workspace) {
			return fmt.Errorf("-reuse-from %s has no %s: score the source first (`scripts score -out %s`)", source, workspace, source)
		}
		if err := copyFiles(workspace, filepath.Join(out, "workspaces", newID), nil); err != nil {
			return err
		}
		for _, suffix := range []string{".jsonl", "." + triageLogName} {
			oldFile := filepath.Join(source, "traces", oldID+suffix)
			if !exists(oldFile) && suffix == ".jsonl" {
				return fmt.Errorf("-reuse-from %s has no trace %s", source, oldFile)
			}
			if exists(oldFile) {
				if err := copyOne(oldFile, filepath.Join(out, "traces", newID+suffix)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
