package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

// judgeReserveUSD is kept out of the run budget so the judgements still fit under the cap.
const judgeReserveUSD = 1.5

// The three-arm run of card 440 has a cap of US$ 50 and stops at US$ 45.
const (
	threeArmCapUSD    = 50.0
	threeArmMarginUSD = 5.0
)

func roundDir(out string, round int) string {
	return filepath.Join(out, fmt.Sprintf("round-%d", round))
}

// roundOf is the inverse of roundDir: the number N of ".../round-N".
func roundOf(dir string) (int, error) {
	round, err := strconv.Atoi(strings.TrimPrefix(filepath.Base(dir), "round-"))
	if err != nil {
		return 0, fmt.Errorf("round directory %q does not end in round-<number>", dir)
	}
	return round, nil
}

// runRounds runs one with/without pass of every case at a time, so a stop leaves whole pairs.
// It skips rounds already on disk, and stops when the projected total passes the cap.
func runRounds(o abOptions, log io.Writer, evalRound func(dir string, budgetUSD float64) error) error {
	if o.limitUSD() <= judgeReserveUSD {
		return fmt.Errorf("-max-cost-usd %.2f leaves nothing to run: it must be above the US$ %.2f kept for the judge", o.maxCostUSD, o.maxCostUSD-o.limitUSD()+judgeReserveUSD)
	}
	spent := 0.0
	for round := 1; round <= o.runs; round++ {
		dir := roundDir(o.out, round)
		if !exists(filepath.Join(dir, "result.json")) {
			if err := evalRound(dir, o.limitUSD()-judgeReserveUSD-spent); err != nil {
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
		limit := o.limitUSD()
		fmt.Fprintf(log, "round %d/%d done: spent US$ %.2f, projected US$ %.2f, cap US$ %.2f\n", round, o.runs, spent, projected, limit)
		if result.Partial {
			return fmt.Errorf("round %d is partial: spent US$ %.2f of US$ %.2f", round, spent, limit)
		}
		if round < o.runs && projected > limit {
			return fmt.Errorf("stopped after round %d: projected US$ %.2f is above the cap of US$ %.2f", round, projected, limit)
		}
	}
	return nil
}
