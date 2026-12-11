// Command scripts runs and scores the A/B measurement of the dh plugin (see ../README.md).
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type abOptions struct {
	repo, out, cases, model, judge string
	checkModel                     string
	runs, jobs, checkSample        int
	maxCostUSD                     float64
	noJudge                        bool
}

func parseOptions(args []string) (abOptions, error) {
	flags := flag.NewFlagSet("ab-impact", flag.ContinueOnError)
	o := abOptions{}
	flags.StringVar(&o.repo, "repo", ".", "dev-harness checkout")
	flags.StringVar(&o.out, "out", "", "result directory (default evals/results/ab-impact/<time>)")
	flags.StringVar(&o.cases, "cases", "ab-trap-ssrf-sibling,ab-ambiguous-cleanup", "comma-separated case names, or all")
	flags.StringVar(&o.model, "model", "claude-sonnet-5-5", "model of both arms and of their subagents")
	flags.StringVar(&o.judge, "judge-model", "claude-haiku-5-5", "judge of the ambiguous case, of the rubric and of the pairs")
	flags.StringVar(&o.checkModel, "check-model", "claude-sonnet-5-5", "second judge of a sample of pairs")
	flags.IntVar(&o.checkSample, "check-sample", 5, "pairs judged again by -check-model (0 turns it off)")
	flags.BoolVar(&o.noJudge, "no-judge", false, "only read saved judgements, spend nothing on judging")
	flags.IntVar(&o.runs, "runs", 2, "rounds: runs per case and arm")
	flags.IntVar(&o.jobs, "jobs", 2, "runs at the same time inside a round")
	flags.Float64Var(&o.maxCostUSD, "max-cost-usd", 8, "stop when the spent or projected cost passes this")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	var err error
	if o.repo, err = filepath.Abs(o.repo); err != nil {
		return o, err
	}
	if o.out != "" {
		o.out, err = filepath.Abs(o.out)
	}
	return o, err
}

func (o abOptions) casesDir() string { return filepath.Join(o.repo, "evals", "ab-impact", "cases") }

func (o abOptions) caseNames() []string {
	if o.cases == "all" {
		return caseLabels
	}
	return strings.Split(o.cases, ",")
}

// cleanEnv drops the parent session's CLAUDE_* settings, keeping only where the login lives.
func cleanEnv(parent []string) []string {
	env := []string{}
	for _, entry := range parent {
		key, _, _ := strings.Cut(entry, "=")
		if key != "CLAUDE_CONFIG_DIR" && (strings.HasPrefix(key, "CLAUDE") || key == "ENABLE_CLAUDEAI_MCP_SERVERS") {
			continue
		}
		env = append(env, entry)
	}
	return env
}

// childEnv applies the two sandbox fixes and pins every model alias, so no dh subagent can run
// on a costlier model than the one being measured (README).
func childEnv(parent []string, tmpDir, goroot, model string) []string {
	env := cleanEnv(parent)
	path := strings.Join([]string{goroot, filepath.Join(goroot, "bin"), os.Getenv("PATH")}, string(os.PathListSeparator))
	for _, alias := range []string{"OPUS", "SONNET", "HAIKU", "FABLE"} {
		env = append(env, "ANTHROPIC_DEFAULT_"+alias+"_MODEL="+model)
	}
	return append(env, "TMPDIR="+tmpDir, "GOROOT="+goroot, "PATH="+path)
}

func (o abOptions) judging() judgeOptions {
	options := judgeOptions{Model: o.judge, CheckModel: o.checkModel, Sample: o.checkSample, Ask: cliJudge}
	if o.checkSample == 0 {
		options.CheckModel = ""
	}
	if o.noJudge {
		options.Ask = nil
	}
	return options
}

// runEval stages the plugin and calls the paid CLI. It checks the oracles first, so nothing is spent on a broken one.
func runEval(o abOptions, run testRunner) error {
	for _, name := range o.caseNames() {
		if err := calibrateOracle(filepath.Join(o.casesDir(), name), run); err != nil {
			return err
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	// Outside /tmp: the CLI sandbox denies writes there, which would make the workspace read-only.
	tmpDir := filepath.Join(cache, "dh-ab-eval")
	if err := os.MkdirAll(tmpDir, 0o700); err != nil {
		return err
	}
	staged, err := os.MkdirTemp(tmpDir, "plugin-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	if err := stagePlugin(filepath.Join(o.repo, "dist", "claude-code", "dev-harness"), o.casesDir(), o.caseNames(), staged); err != nil {
		return err
	}
	goroot, err := toolRoot("go")
	if err != nil {
		return err
	}
	return runRounds(o, os.Stderr, func(dir string, budgetUSD float64) error {
		cmd := exec.Command("claude", "plugin", "eval", staged, "--eval-dir", "ab", "--ablation", "with-without",
			"--runs", "1", "-j", strconv.Itoa(o.jobs), "--scaffold", "--keep-temp", "--trust-plugin", "--no-publish",
			"--model", o.model, "--judge-model", o.judge, "--max-cost-usd", fmt.Sprintf("%.2f", budgetUSD), "--threshold", "0",
			"--output-dir", dir, "--json", filepath.Join(dir, "result.json"), "--allow-tools", "Bash", "Write", "Edit")
		cmd.Env = childEnv(os.Environ(), tmpDir, goroot, o.model)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	})
}

func abImpact(args []string) error {
	if len(args) == 0 || (args[0] != "run" && args[0] != "score") {
		return fmt.Errorf("usage: scripts run|score [flags]; received %q", args)
	}
	o, err := parseOptions(args[1:])
	if err != nil {
		return err
	}
	run, err := sandboxRunner()
	if err != nil {
		return err
	}
	if args[0] == "run" {
		if o.out == "" {
			o.out = filepath.Join(o.repo, "evals", "results", "ab-impact", time.Now().UTC().Format("20060102-150405"))
		}
		if err := os.MkdirAll(o.out, 0o755); err != nil {
			return err
		}
		fmt.Println("results:", o.out)
		if err := runEval(o, run); err != nil {
			// Whole rounds already paid are still scored; the stop is the first line the caller sees.
			fmt.Fprintln(os.Stderr, "run stopped:", err)
		}
	}
	if o.out == "" {
		return fmt.Errorf("score needs -out <result directory>")
	}
	report, _, err := scoreResult(o.casesDir(), o.out, run, o.judging())
	if err != nil {
		return err
	}
	fmt.Println(report)
	return os.WriteFile(filepath.Join(o.out, "report.md"), []byte(report), 0o644)
}

func main() {
	if err := abImpact(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
