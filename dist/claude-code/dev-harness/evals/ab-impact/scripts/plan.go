package main

import (
	"fmt"
	"sort"
)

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
	RoutedOnly  bool // -routed-only: one call, the branch plugin with --ablation none; no full and no without arm
}

type roundPlan struct {
	Imported    []string
	Invocations []invocation
}

// planRound decides, without side effects, which cases are imported and which calls of the CLI a round makes.
func planRound(in planInput) roundPlan {
	if in.RoutedOnly {
		return roundPlan{Invocations: []invocation{{Name: "routed-only", Role: roleRoutedOnly, Ablation: "none", Cases: in.Cases}}}
	}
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

// pluginArm checks the arms the CLI returned for one case against what the call asked for and names the one that carries the plugin.
// With-without must return exactly "with" and "without"; ablation none returns one arm, whose name is unverified so any name but "without" is taken.
// Anything else is an error: a merged round with a missing or arbitrary arm would be scored as if it were whole.
func pluginArm(one invocation, caseName string, arms map[string][]evalRun) (string, error) {
	plugin := ""
	for name, runs := range arms {
		if name != "without" {
			plugin = name
		}
		if len(runs) == 0 {
			return "", armsError(one, caseName, arms, "every arm with at least one run")
		}
	}
	switch {
	case one.Ablation == "with-without" && len(arms) == 2 && plugin == "with" && len(arms["without"]) > 0:
		return plugin, nil
	case one.Ablation == "none" && len(arms) == 1 && plugin != "":
		return plugin, nil
	}
	return "", armsError(one, caseName, arms, map[string]string{"with-without": `exactly "with" and "without"`, "none": `exactly one arm other than "without"`}[one.Ablation])
}

func armsError(one invocation, caseName string, arms map[string][]evalRun, expected string) error {
	received := []string{}
	for name, runs := range arms {
		received = append(received, fmt.Sprintf("%s(%d runs)", name, len(runs)))
	}
	sort.Strings(received)
	return fmt.Errorf("case %s, call %q (--ablation %s): the CLI returned arms %v, expected %s; the round is not scored", caseName, one.Name, one.Ablation, received, expected)
}

// canonicalArms renames the arms of one case's result for the merged round, dropping the ones a role does not own.
func canonicalArms(one invocation, caseName string, arms map[string][]evalRun) (map[string][]evalRun, error) {
	if one.Role == roleLegacy {
		return arms, nil
	}
	plugin, err := pluginArm(one, caseName, arms)
	if err != nil {
		return nil, err
	}
	switch one.Role {
	case roleRouted:
		return map[string][]evalRun{"routed": arms[plugin], "without": arms["without"]}, nil
	case roleRoutedOnly:
		return map[string][]evalRun{"routed": arms[plugin]}, nil
	}
	return map[string][]evalRun{"full": arms[plugin]}, nil
}
