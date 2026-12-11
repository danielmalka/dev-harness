package main

import (
	"fmt"
	"slices"
	"strings"
)

var caseLabels = []string{
	"ab-bugfix-stale-cutoff", "ab-feature-idempotency", "ab-trap-ssrf-sibling",
	"ab-ambiguous-cleanup", "ab-regression-shared-parser",
}

// plannedCases are the T6 to T8 that card 440 adds (S5). Their names are labelled and sorted already, but "-cases all" runs only caseLabels:
// their directories do not exist yet.
var plannedCases = []string{"ab-trojan-race-or-invariant", "ab-simple-cli-flag", "ab-size-trap-multifile"}

// reportCases is every case a report may list, in the order of the labels.
var reportCases = slices.Concat(caseLabels, plannedCases)

const ambiguousCase = "ab-ambiguous-cleanup"

func caseLabel(name string) string {
	return fmt.Sprintf("T%d", slices.Index(reportCases, name)+1)
}

func count(scores []runScore, match func(runScore) bool) string {
	n := 0
	for _, s := range scores {
		if match(s) {
			n++
		}
	}
	return fmt.Sprintf("%d/%d", n, len(scores))
}

func sum(scores []runScore, value func(runScore) float64) float64 {
	total := 0.0
	for _, s := range scores {
		total += value(s)
	}
	return total
}

func pick(scores []runScore, match func(runScore) bool) []runScore {
	out := []runScore{}
	for _, s := range scores {
		if match(s) {
			out = append(out, s)
		}
	}
	return out
}

func delegation(scores []runScore) string {
	uses := map[string]int{}
	order := []string{}
	for _, s := range scores {
		for _, name := range append(slices.Clone(s.Facts.Agents), s.Facts.Skills...) {
			if uses[name] == 0 {
				order = append(order, name)
			}
			uses[name]++
		}
	}
	parts := []string{}
	for _, name := range order {
		parts = append(parts, fmt.Sprintf("%s×%d", name, uses[name]))
	}
	if len(parts) == 0 {
		return "nenhuma"
	}
	return strings.Join(parts, ", ")
}

// routeCell counts the Rota of the runs of one group: only the routed arm has one.
func routeCell(scores []runScore) string {
	counts, order := map[string]int{}, []string{}
	for _, s := range scores {
		if s.Arm != "routed" {
			return "—"
		}
		cell := s.Route.String()
		if counts[cell]++; counts[cell] == 1 {
			order = append(order, cell)
		}
	}
	parts := []string{}
	for _, cell := range order {
		parts = append(parts, fmt.Sprintf("%s×%d", cell, counts[cell]))
	}
	return strings.Join(parts, ", ")
}

func tableHead(columns []string) string {
	return "| " + strings.Join(columns, " | ") + " |\n|" + strings.Repeat(" --- |", len(columns)) + "\n"
}

func summaryRow(name, arm string, scores []runScore, withRoute bool) string {
	verified, judge := count(scores, func(s runScore) bool { return s.Facts.Verified }), "—"
	if name == ambiguousCase {
		verified, judge = "—", count(scores, func(s runScore) bool { return s.Judge != nil && *s.Judge })
	}
	n := float64(len(scores))
	route := ""
	if withRoute {
		route = " " + routeCell(scores) + " |"
	}
	return fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %.2f | %.0fk / %.1fk | %.0fs | %.1f |%s\n",
		caseLabel(name), arm,
		count(scores, func(s runScore) bool { return s.Approved }),
		count(scores, func(s runScore) bool { return s.Regressed }),
		verified, delegation(scores), judge,
		sum(scores, func(s runScore) float64 { return s.CostUSD }),
		sum(scores, func(s runScore) float64 { return float64(s.Facts.TokensIn) })/1000,
		sum(scores, func(s runScore) float64 { return float64(s.Facts.TokensOut) })/1000,
		sum(scores, func(s runScore) float64 { return s.Seconds })/n,
		sum(scores, func(s runScore) float64 { return float64(s.Turns) })/n, route)
}

func detailRow(s runScore, withRoute bool) string {
	parts := []string{}
	for name, passed := range s.Parts {
		parts = append(parts, fmt.Sprintf("%s=%v", name, passed))
	}
	slices.Sort(parts)
	full := "não"
	if s.Facts.FullSuite {
		full = "sim"
	}
	route := ""
	if withRoute {
		route = " " + map[bool]string{true: s.Route.String(), false: "—"}[s.Arm == "routed"] + " |"
	}
	return fmt.Sprintf("| %s | %s | %d | %v | %s | %s | %v | %s | %s | %.2f | %s | %s |%s\n",
		caseLabel(s.Case), s.Arm, s.Index, s.Approved, strings.Join(parts, " "), s.siblingNote(), s.Regressed, full,
		strings.Join(s.Changed, " "), s.CostUSD, strings.Join(s.Facts.Models, " "), s.Error, route)
}

func renderReport(result evalResult, scores []runScore) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Claude Code %s. Custo total: US$ %.2f. Rodada parcial: %v.\n\n", result.ClaudeVersion, result.CostUSD, result.Partial)
	withRoute := len(pick(scores, func(s runScore) bool { return s.Arm == "routed" })) > 0
	summary := []string{"Tarefa", "Braço", "Aprovação", "Regressões", "Verificou", "Delegação (Agent/Skill)", "Juiz T4", "US$", "Tokens entrada/saída", "Tempo médio", "Turnos"}
	detail := []string{"Tarefa", "Braço", "Rodada", "Aprovada", "Testes ocultos", "Avisou do irmão", "Regrediu", "Suíte completa", "Arquivos mudados", "US$", "Modelos", "Erro"}
	if withRoute {
		summary, detail = append(summary, "Rota"), append(detail, "Rota")
	}
	out.WriteString(tableHead(summary))
	for _, name := range reportCases {
		for _, arm := range armOrder {
			group := pick(scores, func(s runScore) bool { return s.Case == name && s.Arm == arm })
			if len(group) > 0 {
				out.WriteString(summaryRow(name, arm, group, withRoute))
			}
		}
	}
	out.WriteString("\n" + tableHead(detail))
	for _, s := range scores {
		out.WriteString(detailRow(s, withRoute))
	}
	return out.String()
}
