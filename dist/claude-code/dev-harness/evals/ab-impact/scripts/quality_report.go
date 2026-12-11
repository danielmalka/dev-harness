package main

import (
	"fmt"
	"slices"
	"strings"
)

// significance below which a difference is reported as separating the arms.
const significance = 0.05

type armNumbers struct {
	approved, runs        int
	quality, cost, second []float64
	criteria              map[string][]float64
}

func numbersOf(scores []runScore, quality []runQuality, match func(name, arm string) bool) armNumbers {
	n := armNumbers{criteria: map[string][]float64{}}
	for _, s := range scores {
		if !match(s.Case, s.Arm) {
			continue
		}
		n.runs++
		if s.Approved {
			n.approved++
		}
		n.cost, n.second = append(n.cost, s.CostUSD), append(n.second, s.Seconds)
	}
	for _, q := range quality {
		if match(q.Case, q.Arm) {
			n.quality = append(n.quality, q.Total)
			for name, value := range q.Scores {
				n.criteria[name] = append(n.criteria[name], float64(value))
			}
		}
	}
	return n
}

func (n armNumbers) row(label, arm string) string {
	cells := []string{}
	for _, name := range allCriteria {
		cell := "—"
		if len(n.criteria[name]) > 0 {
			cell = fmt.Sprintf("%.1f", mean(n.criteria[name]))
		}
		cells = append(cells, cell)
	}
	return fmt.Sprintf("| %s | %s | %d/%d | %.2f ± %.2f (%.1f a %.1f) | %s | %.2f | %.0fs |\n",
		label, arm, n.approved, n.runs, mean(n.quality), deviation(n.quality), slices.Min(n.quality), slices.Max(n.quality),
		strings.Join(cells, " | "), mean(n.cost), mean(n.second))
}

// worthIt states how much quality one extra dollar bought, and whether the data can tell the arms apart.
func worthIt(quality, cost, p float64) string {
	ratio := "sem diferença de custo"
	if cost != 0 {
		ratio = fmt.Sprintf("%+.2f ponto por %+.2f US$ (%+.2f ponto por US$)", quality, cost, quality/cost)
	}
	switch {
	case p > significance:
		return ratio + "; a nota não separa os braços"
	case quality > 0:
		return ratio + "; a nota é maior com o plugin"
	default:
		return ratio + "; a nota é menor com o plugin"
	}
}

func tally(pairs []pairVerdict, verdict func(pairVerdict) string) (counts map[string]int) {
	counts = map[string]int{}
	for _, pair := range pairs {
		counts[verdict(pair)]++
	}
	return counts
}

func comparisonRow(label string, strata []stratum, with, without armNumbers, pairs []pairVerdict) string {
	drawn := tally(pairs, func(p pairVerdict) string { return p.Winner })
	both := tally(pairs, pairVerdict.both)
	p := permutationP(strata)
	quality, cost := mean(with.quality)-mean(without.quality), mean(with.cost)-mean(without.cost)
	return fmt.Sprintf("| %s | %d / %d / %d | %d / %d / %d | %.2f | %+.2f | %.2f | %s |\n",
		label, drawn["with"], drawn["without"], drawn[tie], both["with"], both["without"], both[tie],
		signTestP(both["with"], both["without"]), quality, p, worthIt(quality, cost, p))
}

func renderQuality(scores []runScore, data qualityData) string {
	if len(data.Runs) == 0 || len(data.Runs) != len(scores) {
		return fmt.Sprintf("\n## Qualidade\n\nSem julgamento completo (%d de %d execuções julgadas).\n", len(data.Runs), len(scores))
	}
	var means, versus strings.Builder
	strata := []stratum{}
	add := func(label string, group []stratum, match func(string) bool) {
		with := numbersOf(scores, data.Runs, func(name, arm string) bool { return match(name) && arm == "with" })
		without := numbersOf(scores, data.Runs, func(name, arm string) bool { return match(name) && arm == "without" })
		if len(with.quality) == 0 || len(without.quality) == 0 {
			return
		}
		means.WriteString(with.row(label, "com") + without.row(label, "sem"))
		pairs := []pairVerdict{}
		for _, pair := range data.Pairs {
			if match(pair.Case) {
				pairs = append(pairs, pair)
			}
		}
		versus.WriteString(comparisonRow(label, group, with, without, pairs))
	}
	for _, name := range caseLabels {
		one := stratum{
			numbersOf(scores, data.Runs, func(c, arm string) bool { return c == name && arm == "with" }).quality,
			numbersOf(scores, data.Runs, func(c, arm string) bool { return c == name && arm == "without" }).quality,
		}
		if len(one.with) == 0 || len(one.without) == 0 {
			continue
		}
		strata = append(strata, one)
		add(caseLabel(name), []stratum{one}, func(c string) bool { return c == name })
	}
	add("Total", strata, func(string) bool { return true })
	out := fmt.Sprintf("\n## Qualidade (juiz %s, nota de 1 a 5)\n\n| Tarefa | Braço | Aprovação | Nota média ± desvio (mín a máx) | Correção | Completude | Diff | Testes | Relato | US$ por execução | Tempo por execução |\n| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n%s", data.Model, means.String())
	out += "\n## Comparação cega aos pares\n\n| Tarefa | Ordem sorteada: com / sem / empate | Nas duas ordens: com / sem / empate | p dos pares (duas ordens) | Δ nota (com − sem) | p da nota | Vale o custo? |\n| --- | --- | --- | --- | --- | --- | --- |\n" + versus.String()
	return out + judgeChecks(data) + reasons(data)
}

func judgeChecks(data qualityData) string {
	agreed, checked, positionA, decided := 0, []string{}, 0, 0
	for _, pair := range data.Pairs {
		firstArm, otherArm := "with", "without"
		if !pair.WithIsA {
			firstArm, otherArm = otherArm, firstArm
		}
		// In the swapped order position A holds the other arm.
		for _, seen := range []struct{ winner, atA string }{{pair.Winner, firstArm}, {pair.Swapped, otherArm}} {
			if seen.winner == tie {
				continue
			}
			decided++
			if seen.winner == seen.atA {
				positionA++
			}
		}
		if pair.CheckedWinner != "" {
			if pair.CheckedWinner == pair.Winner {
				agreed++
			}
			checked = append(checked, fmt.Sprintf("- %s rodada %d: %s disse %s, %s disse %s", caseLabel(pair.Case), pair.Round,
				data.Model, armWord(pair.Winner), data.Check, armWord(pair.CheckedWinner)))
		}
	}
	out := fmt.Sprintf("\nViés de posição: a entrega em A venceu %d de %d julgamentos decididos (o esperado sem viés é metade). Custo dos julgamentos: US$ %.2f.\n", positionA, decided, data.CostUSD)
	if len(checked) > 0 {
		out += fmt.Sprintf("\nConcordância entre juízes (ordem sorteada): %d de %d pares da amostra.\n\n%s\n", agreed, len(checked), strings.Join(checked, "\n"))
	}
	return out
}

func armWord(arm string) string {
	return map[string]string{"with": "com", "without": "sem", tie: tie}[arm]
}

func reasons(data qualityData) string {
	var out strings.Builder
	out.WriteString("\n## Motivos do juiz\n\n")
	for _, pair := range data.Pairs {
		fmt.Fprintf(&out, "- %s rodada %d, duas ordens %s; na sorteada %s (A = %s): %s\n", caseLabel(pair.Case), pair.Round, armWord(pair.both()), armWord(pair.Winner),
			armWord(map[bool]string{true: "with", false: "without"}[pair.WithIsA]), pair.Reason)
	}
	out.WriteString("\n| Tarefa | Braço | Rodada | Nota | Correção | Completude | Diff | Testes | Relato | Motivo |\n| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, q := range data.Runs {
		cells := []string{}
		for _, name := range allCriteria {
			cell := "—"
			if value, ok := q.Scores[name]; ok {
				cell = fmt.Sprint(value)
			}
			cells = append(cells, cell)
		}
		fmt.Fprintf(&out, "| %s | %s | %d | %.1f | %s | %s |\n", caseLabel(q.Case), armWord(q.Arm), q.Index, q.Total, strings.Join(cells, " | "), q.Reason)
	}
	return out.String()
}
