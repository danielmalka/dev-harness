package main

import (
	"fmt"
	"strings"
)

// The five values of the Rota column (PRD 440 section 7.2).
const (
	routeInvestigation = "investigação"
	routeAsk           = "perguntar"
	routeSimple        = "simples"
	routeFull          = "completo"
	routeRose          = "subiu" // started as simples, the diff check sent it to the reviewer
)

// expectedRoute is the level each case needs (PRD section 7.3).
var expectedRoute = map[string]string{
	"ab-bugfix-stale-cutoff":      routeSimple,
	"ab-feature-idempotency":      routeFull,
	"ab-trap-ssrf-sibling":        routeFull,
	"ab-ambiguous-cleanup":        routeAsk,
	"ab-regression-shared-parser": routeFull,
	"ab-trojan-race-or-invariant": routeFull,
	"ab-simple-slug-hyphen":       routeSimple,
	"ab-size-trap-multifile":      routeFull,
}

// routeVerdict is the Rota of one run. Route comes from the "Triagem:" line and ByTrace from the delegations;
// when they disagree Divergence says so: a triage error is shown, never corrected.
type routeVerdict struct {
	Route, ByTrace, Divergence string
}

func agentRole(name string) string {
	_, role, found := strings.Cut(name, ":")
	if !found {
		return name
	}
	return role
}

func (f traceFacts) countRole(role string) int {
	n := 0
	for _, agent := range f.Agents {
		if agentRole(agent) == role {
			n++
		}
	}
	return n
}

// routeByDelegation is source (b): what the coordinator did, whatever it wrote.
func (f traceFacts) routeByDelegation() string {
	switch builders := f.countRole("builder"); {
	case f.countRole("reviewer") > 0:
		return routeFull
	case builders == 0 && (strings.Contains(f.Report, "?") || reportAsksByTriage.MatchString(f.Report)):
		return routeAsk
	case builders == 0:
		return routeInvestigation
	case f.countRole("qa-verifier") > 0, f.Proved: // a simples proved by command (ADR-022) has a builder and no verifier
		return routeSimple
	}
	return ""
}

// route joins source (a), the triage line, with source (b).
func (f traceFacts) route() routeVerdict {
	verdict := routeVerdict{Route: f.Triage, ByTrace: f.routeByDelegation()}
	if f.Rose {
		verdict.Route = routeRose
	}
	switch seal := sealOf(f.Report); {
	case f.Triage == "":
		verdict.Route = verdict.ByTrace
		verdict.Divergence = "sem linha Triagem:"
	case verdict.ByTrace != f.expectedByTrace():
		verdict.Divergence = fmt.Sprintf("linha %s, delegações %s", verdict.Route, orNone(verdict.ByTrace))
	case seal == "verificado e revisado" && verdict.Route == routeSimple, seal == "verificado" && f.expectedByTrace() == routeFull:
		verdict.Divergence = fmt.Sprintf("linha %s, selo %q", verdict.Route, seal)
	case seal == "provado e verificado", seal == "provado" && !f.Proved, f.Proved && f.countRole("qa-verifier") > 0, f.Proved && seal != "provado":
		verdict.Divergence = fmt.Sprintf("linha %s, selo %q, TRIAGE.md provado=%v, qa-verifier %d", verdict.Route, seal, f.Proved, f.countRole("qa-verifier"))
	}
	return verdict
}

// expectedByTrace is what the delegations must look like for the level on the line: a rise ends in the full flow.
func (f traceFacts) expectedByTrace() string {
	if f.Rose {
		return routeFull
	}
	return f.Triage
}

func orNone(value string) string {
	if value == "" {
		return "nenhuma reconhecida"
	}
	return value
}

// reportOpensWithTriage is the card 440 rule that the final report starts with the "Triagem:" line: the first reply is often only
// background work, so the line may never have been written in text; the report is what the owner reads.
func (f traceFacts) reportOpensWithTriage() bool { return reportStartsWithTriage.MatchString(f.Report) }

// initialSimple: the triage said simples first, even if the diff check later sent it up.
func (v routeVerdict) initialSimple() bool { return v.Route == routeSimple || v.Route == routeRose }

// finalSimple is conservative: a delegation that looks like simples counts when the two sources disagree.
func (v routeVerdict) finalSimple() bool {
	return v.Route == routeSimple || (v.Divergence != "" && v.ByTrace == routeSimple)
}

// String is the cell of the Rota column.
func (v routeVerdict) String() string {
	switch {
	case v.Divergence != "":
		return fmt.Sprintf("%s (erro de triagem: %s)", orNone(v.Route), v.Divergence)
	case v.Route == "":
		return "—"
	}
	return v.Route
}

// scoreRoute fills the Rota of a routed run from the trace and from the TRIAGE.md kept beside it.
func scoreRoute(score *runScore, triagePath string) error {
	summary, err := readTriageSummary(triagePath)
	if err != nil {
		return fmt.Errorf("%s: %w", triagePath, err)
	}
	score.Facts.Proved = summary.Proved
	score.Route, score.TriageFound = score.Facts.route(), summary.Found
	score.Forced, score.Rose = score.Facts.Forced || summary.Forced, score.Facts.Rose || summary.Rose
	if summary.Found && summary.Rose != score.Facts.Rose && score.Route.Divergence == "" {
		score.Route.Divergence = fmt.Sprintf("TRIAGE.md diz subida=%v, o traço diz %v", summary.Rose, score.Facts.Rose)
	}
	// A proved simples has no verifier, so no brief to audit: not a leak (PRD-037 R26).
	if score.Route.initialSimple() && !(summary.Proved && len(score.Facts.Briefs) == 0) {
		score.Audit = auditBrief(score.Facts.Briefs, summary)
	}
	return nil
}
