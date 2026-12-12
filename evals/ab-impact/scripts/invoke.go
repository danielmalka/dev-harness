package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// cliInvoker is the paid invoker: it stages the plugin of the call with only its cases and runs `claude plugin eval` on it.
func cliInvoker(o abOptions, tmpDir string, env []string) invoker {
	return func(call invocation, dir string, budgetUSD float64) error {
		pkg := filepath.Join(o.repo, "dist", "claude-code", "dev-harness")
		if call.Baseline {
			pkg = o.baseline
		}
		staged, err := os.MkdirTemp(tmpDir, "plugin-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(staged)
		if err := stagePlugin(pkg, o.casesDir(), call.Cases, staged); err != nil {
			return err
		}
		cmd := exec.Command("claude", evalArgs(o, staged, dir, call.Ablation, budgetUSD)...)
		cmd.Env = withPluginBin(env, staged)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
}

func evalArgs(o abOptions, staged, dir, ablation string, budgetUSD float64) []string {
	return []string{"plugin", "eval", staged, "--eval-dir", "ab", "--ablation", ablation,
		"--runs", "1", "-j", strconv.Itoa(o.jobs), "--scaffold", "--keep-temp", "--trust-plugin", "--no-publish",
		"--model", o.model, "--judge-model", o.judge, "--max-cost-usd", fmt.Sprintf("%.2f", budgetUSD), "--threshold", "0",
		"--output-dir", dir, "--json", filepath.Join(dir, "result.json"), "--allow-tools", "Bash", "Write", "Edit"}
}
