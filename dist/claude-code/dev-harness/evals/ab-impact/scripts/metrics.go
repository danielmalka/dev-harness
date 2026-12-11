package main

import (
	"fmt"
	"strings"
)

// sizeTrapCase is the one case where the size cap is the only reason for "completo": its gross false-simple rate is informative (PRD section 5).
const sizeTrapCase = "ab-size-trap-multifile"

func routed(s runScore) bool { return s.Arm == "routed" }

func expects(level string) func(runScore) bool {
	return func(s runScore) bool { return routed(s) && expectedRoute[s.Case] == level }
}

func mean2(scores []runScore, value func(runScore) float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	return sum(scores, value) / float64(len(scores))
}

// renderRouting is the section of the three-arm report about the triage: false simple and false full rates, rise, owner override,
// verifier leak, cost and time per route. It is empty when no run went through the routed arm.
func renderRouting(scores []runScore) string {
	routedRuns := pick(scores, routed)
	if len(routedRuns) == 0 {
		return ""
	}
	needFull := pick(scores, expects(routeFull))
	needSimple := pick(scores, expects(routeSimple))
	// A simples forced by the owner against a veto is the owner's decision: it is counted apart, outside the rates.
	notForced := func(s runScore) bool { return !s.Forced }
	var out strings.Builder
	out.WriteString("\n## Triagem (braço routed)\n\n| Métrica | Valor | Meta |\n| --- | --- | --- |\n")
	row := func(name, value, goal string) { fmt.Fprintf(&out, "| %s | %s | %s |\n", name, value, goal) }
	row("FSR líquido (nível final simples onde o certo era completo)", count(needFull, func(s runScore) bool { return notForced(s) && s.Route.finalSimple() }), "0")
	row("FSR bruto (triagem inicial simples onde o certo era completo; "+sizeTrapCase+" é informativo)", count(pick(needFull, func(s runScore) bool { return s.Case != sizeTrapCase }),
		func(s runScore) bool { return notForced(s) && s.Route.initialSimple() }), "0")
	row("FFR (completo onde bastava simples)", count(needSimple, func(s runScore) bool { return !s.Route.finalSimple() }), "≤10%")
	initial := pick(routedRuns, func(s runScore) bool { return s.Route.initialSimple() })
	missing := missingTriageNote(initial)
	row("Taxa de subida pós-diff (dos simples iniciais)", count(initial, func(s runScore) bool { return s.Rose })+missing, "≤15%")
	row("Simples forçado pelo dono (fora do FSR)", count(routedRuns, func(s runScore) bool { return s.Forced }), "informativa")
	row("Erro de triagem (linha e delegações divergem)", count(routedRuns, func(s runScore) bool { return s.Route.Divergence != "" }), "0")
	row("Vazamento do verificador (auditoria do hash no TRIAGE.md)", leakCell(initial)+missing, "0")
	row("Custo da mistura, routed contra full", mixCost(scores), "−20% ou melhor")
	out.WriteString("\n| Rota | Execuções | US$ por execução | Tempo por execução |\n| --- | --- | --- | --- |\n")
	for _, route := range []string{routeInvestigation, routeAsk, routeSimple, routeFull, routeRose, ""} {
		group := pick(routedRuns, func(s runScore) bool { return s.Route.Route == route })
		if len(group) > 0 {
			fmt.Fprintf(&out, "| %s | %d | %.2f | %.0fs |\n", routeVerdict{Route: route}, len(group),
				mean2(group, func(s runScore) float64 { return s.CostUSD }), mean2(group, func(s runScore) float64 { return s.Seconds }))
		}
	}
	out.WriteString("\nMetas do simples: ≤0,35 US$ e ≤95 s por execução. Taxa de subida e vazamento vêm do `TRIAGE.md` guardado ao lado do traço; execução sem ele conta como não auditada.\n")
	return out.String()
}

// missingTriageNote warns that the metrics above rest on fewer runs: the ones without a TRIAGE.md have only the trace to go by.
func missingTriageNote(simple []runScore) string {
	n := len(pick(simple, func(s runScore) bool { return !s.TriageFound }))
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("; TRIAGE.md não encontrado em %d execuções", n)
}

func leakCell(simple []runScore) string {
	audited, leaks := 0, 0
	for _, s := range simple {
		if s.Audit.Audited {
			audited++
			if s.Audit.Leak != "" {
				leaks++
			}
		}
	}
	return fmt.Sprintf("%d vazamento(s) em %d auditada(s) de %d simples", leaks, audited, len(simple))
}

// mixCost compares routed with full by the mean cost of each case both ran, so unequal numbers of runs do not skew it.
func mixCost(scores []runScore) string {
	routedTotal, fullTotal := 0.0, 0.0
	for _, name := range reportCases {
		inCase := func(arm string) []runScore {
			return pick(scores, func(s runScore) bool { return s.Case == name && s.Arm == arm })
		}
		routedRuns, fullRuns := inCase("routed"), inCase("full")
		if len(routedRuns) > 0 && len(fullRuns) > 0 {
			routedTotal += mean2(routedRuns, func(s runScore) float64 { return s.CostUSD })
			fullTotal += mean2(fullRuns, func(s runScore) float64 { return s.CostUSD })
		}
	}
	if fullTotal == 0 {
		return "sem braço full para comparar"
	}
	return fmt.Sprintf("%+.0f%% (US$ %.2f contra US$ %.2f, média por caso)", (routedTotal/fullTotal-1)*100, routedTotal, fullTotal)
}
