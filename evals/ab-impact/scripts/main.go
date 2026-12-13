// Command scripts runs and scores the A/B measurement of the dh plugin (see ../README.md).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type abOptions struct {
	repo, out, cases, model, judge string
	checkModel                     string
	runs, jobs, checkSample        int
	maxCostUSD                     float64
	noJudge                        bool

	// Three-arm round (card 440): the baseline plugin is the "full" arm; results of an earlier round can stand in for it and for "without".
	baseline, reuseFrom string
	skipWithout         bool
	routedOnly          bool // one arm, the branch plugin: for a case whose other arms are not wanted (the R4 case, card 440)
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
	flags.Float64Var(&o.maxCostUSD, "max-cost-usd", 8, "stop when the spent or projected cost passes this (3-arm default: 50, stopping US$ 5 earlier)")
	flags.StringVar(&o.baseline, "baseline-plugin", "", "package directory of the baseline plugin (dist/claude-code/dev-harness of the tag): adds the full arm")
	flags.StringVar(&o.reuseFrom, "reuse-from", "", "result directory whose full and without runs stand in for the ones of unchanged cases (needs -baseline-plugin)")
	flags.BoolVar(&o.skipWithout, "skip-without", false, "the baseline call runs one arm only: without is already measured (needs -baseline-plugin)")
	flags.BoolVar(&o.routedOnly, "routed-only", false, "run the routed arm only (this checkout's plugin, --ablation none); excludes -baseline-plugin, -reuse-from and -skip-without, and needs -max-cost-usd")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if err := o.checkThreeArm(flags); err != nil {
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

// checkThreeArm refuses the flags that only make sense with a baseline, and moves the default cap of the three-arm run.
func (o *abOptions) checkThreeArm(flags *flag.FlagSet) error {
	if o.routedOnly && (o.baseline != "" || o.reuseFrom != "" || o.skipWithout) {
		return fmt.Errorf("-routed-only runs one arm and excludes -baseline-plugin %q, -reuse-from %q and -skip-without=%v", o.baseline, o.reuseFrom, o.skipWithout)
	}
	capSet := false
	flags.Visit(func(f *flag.Flag) { capSet = capSet || f.Name == "max-cost-usd" })
	if o.routedOnly && !capSet {
		return fmt.Errorf("-routed-only needs -max-cost-usd set explicitly: the call has no baseline margin, so the default US$ %.0f would not be the US$ 3 cap of the R4 case (use -max-cost-usd 4.5)", o.maxCostUSD)
	}
	if o.baseline == "" {
		if o.reuseFrom != "" || o.skipWithout {
			return fmt.Errorf("-reuse-from %q and -skip-without=%v need -baseline-plugin <dir>", o.reuseFrom, o.skipWithout)
		}
		return nil
	}
	if info, err := os.Stat(o.baseline); err != nil || !info.IsDir() {
		return fmt.Errorf("-baseline-plugin %q: expected the package directory of the baseline plugin (dist/claude-code/dev-harness of the tag)", o.baseline)
	}
	if !capSet {
		o.maxCostUSD = threeArmCapUSD
	}
	return nil
}

// limitUSD is where a run stops: the cap, minus the margin the three-arm run keeps.
func (o abOptions) limitUSD() float64 {
	if o.baseline != "" {
		return o.maxCostUSD - threeArmMarginUSD
	}
	return o.maxCostUSD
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
// on a costlier model than the one being measured (README). It also drops the host's installed dh
// from PATH; cliInvoker puts the staged plugin's bin first on each call.
func childEnv(parent []string, tmpDir, goroot, model string) []string {
	env := cleanEnv(parent)
	hostPath := dropInstalledDhBins(envPath(parent))
	path := goroot + string(os.PathListSeparator) + filepath.Join(goroot, "bin")
	if hostPath != "" { // an empty entry would put the working directory on PATH
		path += string(os.PathListSeparator) + hostPath
	}
	for _, alias := range []string{"OPUS", "SONNET", "HAIKU", "FABLE"} {
		env = append(env, "ANTHROPIC_DEFAULT_"+alias+"_MODEL="+model)
	}
	return setPath(append(env, "TMPDIR="+tmpDir, "GOROOT="+goroot), path)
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

// runEval checks the oracles first, so nothing is spent on a broken one, then runs the rounds through the paid CLI.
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
	goroot, err := toolRoot("go")
	if err != nil {
		return err
	}
	call := cliInvoker(o, tmpDir, childEnv(os.Environ(), tmpDir, goroot, o.model))
	if o.baseline == "" && !o.routedOnly {
		return runRounds(o, os.Stderr, func(dir string, budgetUSD float64) error {
			return call(planRound(planInput{Cases: o.caseNames()}).Invocations[0], dir, budgetUSD)
		})
	}
	reusable, err := o.reusable()
	if err != nil {
		return err
	}
	return runRounds(o, os.Stderr, func(dir string, budgetUSD float64) error {
		round, err := roundOf(dir)
		if err != nil {
			return err
		}
		plan := planRound(planInput{Cases: o.caseNames(), Reusable: reusable, Baseline: true, SkipWithout: o.skipWithout, RoutedOnly: o.routedOnly})
		return runPlanned(plan, o, round, dir, budgetUSD, call)
	})
}

// reusable lists the cases of -reuse-from whose oracle is unchanged, and says on stderr which ones are not.
func (o abOptions) reusable() (map[string]bool, error) {
	if o.reuseFrom == "" {
		return nil, nil
	}
	reusable, changed, err := reusableCases(o.casesDir(), o.caseNames(), o.reuseFrom)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(os.Stderr, "reuse: %d case(s) imported from %s; oracle changed, run in every arm: %v\n", len(reusable), o.reuseFrom, changed)
	return reusable, nil
}

func abImpact(args []string) error {
	if len(args) == 0 || (args[0] != "run" && args[0] != "score" && args[0] != "oracles") {
		return fmt.Errorf("usage: scripts run|score|oracles [flags]; received %q", args)
	}
	o, err := parseOptions(args[1:])
	if err != nil {
		return err
	}
	if args[0] == "oracles" {
		return backfillOracles(o)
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
		if err := writeOracles(o.out, o.casesDir(), o.caseNames()); err != nil {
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
