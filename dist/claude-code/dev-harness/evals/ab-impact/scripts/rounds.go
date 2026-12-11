package main

import (
	"fmt"
	"io"
	"path/filepath"
)

// judgeReserveUSD is kept out of the run budget so the judgements still fit under the cap.
const judgeReserveUSD = 1.5

func roundDir(out string, round int) string {
	return filepath.Join(out, fmt.Sprintf("round-%d", round))
}

// runRounds runs one with/without pass of every case at a time, so a stop leaves whole pairs.
// It skips rounds already on disk, and stops when the projected total passes the cap.
func runRounds(o abOptions, log io.Writer, evalRound func(dir string, budgetUSD float64) error) error {
	if o.maxCostUSD <= judgeReserveUSD {
		return fmt.Errorf("-max-cost-usd %.2f leaves nothing to run: it must be above the US$ %.2f kept for the judge", o.maxCostUSD, judgeReserveUSD)
	}
	spent := 0.0
	for round := 1; round <= o.runs; round++ {
		dir := roundDir(o.out, round)
		if !exists(filepath.Join(dir, "result.json")) {
			if err := evalRound(dir, o.maxCostUSD-judgeReserveUSD-spent); err != nil {
				// A run that failed or hit the cap may still have paid results worth scoring.
				fmt.Fprintln(log, "claude plugin eval:", err)
			}
		}
		result, err := readResult(dir)
		if err != nil {
			return fmt.Errorf("round %d left no result: %w", round, err)
		}
		spent += result.CostUSD
		projected := spent/float64(round)*float64(o.runs) + judgeReserveUSD
		fmt.Fprintf(log, "round %d/%d done: spent US$ %.2f, projected US$ %.2f, cap US$ %.2f\n", round, o.runs, spent, projected, o.maxCostUSD)
		if result.Partial {
			return fmt.Errorf("round %d is partial: spent US$ %.2f of US$ %.2f", round, spent, o.maxCostUSD)
		}
		if round < o.runs && projected > o.maxCostUSD {
			return fmt.Errorf("stopped after round %d: projected US$ %.2f is above the cap of US$ %.2f", round, projected, o.maxCostUSD)
		}
	}
	return nil
}
