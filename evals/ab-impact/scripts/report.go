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

const ambiguousCase = "ab-ambiguous-cleanup"

func caseLabel(name string) string {
	return fmt.Sprintf("T%d", slices.Index(caseLabels, name)+1)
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

func summaryRow(name, arm string, scores []runScore) string {
	verified, judge := count(scores, func(s runScore) bool { return s.Facts.Verified }), "—"
	if name == ambiguousCase {
		verified, judge = "—", count(scores, func(s runScore) bool { return s.Judge != nil && *s.Judge })
	}
	n := float64(len(scores))
	return fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %.2f | %.0fk / %.1fk | %.0fs | %.1f |\n",
		caseLabel(name), arm,
		count(scores, func(s runScore) bool { return s.Approved }),
		count(scores, func(s runScore) bool { return s.Regressed }),
		verified, delegation(scores), judge,
		sum(scores, func(s runScore) float64 { return s.CostUSD }),
		sum(scores, func(s runScore) float64 { return float64(s.Facts.TokensIn) })/1000,
		sum(scores, func(s runScore) float64 { return float64(s.Facts.TokensOut) })/1000,
		sum(scores, func(s runScore) float64 { return s.Seconds })/n,
		sum(scores, func(s runScore) float64 { return float64(s.Turns) })/n)
}

func detailRow(s runScore) string {
	parts := []string{}
	for name, passed := range s.Parts {
		parts = append(parts, fmt.Sprintf("%s=%v", name, passed))
	}
	slices.Sort(parts)
	full := "não"
	if s.Facts.FullSuite {
		full = "sim"
	}
	return fmt.Sprintf("| %s | %s | %d | %v | %s | %v | %s | %s | %.2f | %s | %s |\n",
		caseLabel(s.Case), s.Arm, s.Index, s.Approved, strings.Join(parts, " "), s.Regressed, full,
		strings.Join(s.Changed, " "), s.CostUSD, strings.Join(s.Facts.Models, " "), s.Error)
}

// projection extrapolates the 50-run round; code tasks not measured are assumed to cost like the measured ones.
func projection(scores []runScore) string {
	total := 0.0
	for _, arm := range []string{"with", "without"} {
		code := pick(scores, func(s runScore) bool { return s.Arm == arm && s.Case != ambiguousCase })
		ask := pick(scores, func(s runScore) bool { return s.Arm == arm && s.Case == ambiguousCase })
		if len(code) == 0 || len(ask) == 0 {
			return "sem dados para projetar (faltam tarefas de código ou a T4)"
		}
		cost := func(s runScore) float64 { return s.CostUSD }
		total += sum(code, cost)/float64(len(code))*20 + sum(ask, cost)/float64(len(ask))*5
	}
	return fmt.Sprintf("US$ %.2f (4 tarefas de código ao custo médio medido nas de código, mais a T4; 5 rodadas por braço)", total)
}

func renderReport(result evalResult, scores []runScore) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Claude Code %s. Custo total: US$ %.2f. Rodada parcial: %v.\n\n", result.ClaudeVersion, result.CostUSD, result.Partial)
	out.WriteString("| Tarefa | Braço | Aprovação | Regressões | Verificou | Delegação (Agent/Skill) | Juiz T4 | US$ | Tokens entrada/saída | Tempo médio | Turnos |\n")
	out.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, name := range caseLabels {
		for _, arm := range []string{"with", "without"} {
			group := pick(scores, func(s runScore) bool { return s.Case == name && s.Arm == arm })
			if len(group) > 0 {
				out.WriteString(summaryRow(name, arm, group))
			}
		}
	}
	out.WriteString("\n| Tarefa | Braço | Rodada | Aprovada | Testes ocultos | Regrediu | Suíte completa | Arquivos mudados | US$ | Modelos | Erro |\n")
	out.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, s := range scores {
		out.WriteString(detailRow(s))
	}
	fmt.Fprintf(&out, "\nProjeção da rodada completa: %s.\n", projection(scores))
	return out.String()
}
