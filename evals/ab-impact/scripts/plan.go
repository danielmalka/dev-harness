package main

// Invocation roles. Each one says how its arms are renamed when the round is merged (see canonicalArms).
const (
	roleLegacy     = "legacy"      // the CLI alone: arms stay with/without
	roleRouted     = "routed"      // branch plugin, with-without: with becomes routed, without stays
	roleRoutedOnly = "routed-only" // branch plugin, ablation none: only routed (the other two arms are imported)
	roleFull       = "full"        // baseline plugin: its plugin arm becomes full; any without is dropped
)

// invocation is one call of `claude plugin eval`.
type invocation struct {
	Name     string // sub-directory of the round; empty for the legacy single call
	Role     string
	Baseline bool // stage the -baseline-plugin package instead of this checkout's dist
	Ablation string
	Cases    []string
}

type planInput struct {
	Cases       []string
	Reusable    map[string]bool // cases whose full and without arms come from -reuse-from
	Baseline    bool
	SkipWithout bool
}

type roundPlan struct {
	Imported    []string
	Invocations []invocation
}

// planRound decides, without side effects, which cases are imported and which calls of the CLI a round makes.
func planRound(in planInput) roundPlan {
	if !in.Baseline {
		return roundPlan{Invocations: []invocation{{Role: roleLegacy, Ablation: "with-without", Cases: in.Cases}}}
	}
	plan := roundPlan{}
	var fresh []string
	for _, name := range in.Cases {
		if in.Reusable[name] {
			plan.Imported = append(plan.Imported, name)
		} else {
			fresh = append(fresh, name)
		}
	}
	if len(fresh) > 0 {
		full := invocation{Name: "full", Role: roleFull, Baseline: true, Ablation: "with-without", Cases: fresh}
		if in.SkipWithout {
			full.Ablation = "none"
		}
		plan.Invocations = append(plan.Invocations, invocation{Name: "routed", Role: roleRouted, Ablation: "with-without", Cases: fresh}, full)
	}
	if len(plan.Imported) > 0 {
		plan.Invocations = append(plan.Invocations, invocation{Name: "routed-only", Role: roleRoutedOnly, Ablation: "none", Cases: plan.Imported})
	}
	return plan
}

// pluginArm names the arm that carries the plugin: "with" under with-without. Under --ablation none the CLI's name for it is unverified, so any lone arm other than "without" is accepted.
func pluginArm(arms map[string][]evalRun) string {
	if _, ok := arms["with"]; ok {
		return "with"
	}
	for name := range arms {
		if name != "without" {
			return name
		}
	}
	return ""
}

// canonicalArms renames the arms of one case's result for the merged round, dropping the ones a role does not own.
func canonicalArms(role string, arms map[string][]evalRun) map[string][]evalRun {
	plugin := arms[pluginArm(arms)]
	switch role {
	case roleRouted:
		return map[string][]evalRun{"routed": plugin, "without": arms["without"]}
	case roleRoutedOnly:
		return map[string][]evalRun{"routed": plugin}
	case roleFull:
		return map[string][]evalRun{"full": plugin}
	}
	return arms
}
