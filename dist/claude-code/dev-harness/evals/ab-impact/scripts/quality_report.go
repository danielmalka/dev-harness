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
func worthIt(quality, cost, p float64, subject string) string {
	ratio := "sem diferença de custo"
	if cost != 0 {
		ratio = fmt.Sprintf("%+.2f ponto por %+.2f US$ (%+.2f ponto por US$)", quality, cost, quality/cost)
	}
	switch {
	case p > significance:
		return ratio + "; a nota não separa os braços"
	case quality > 0:
		return ratio + "; a nota é maior com " + armOwner(subject)
	default:
		return ratio + "; a nota é menor com " + armOwner(subject)
	}
}

func armOwner(arm string) string {
	if arm == "with" {
		return "o plugin"
	}
	return "o braço " + arm
}

func tally(pairs []pairVerdict, verdict func(pairVerdict) string) (counts map[string]int) {
	counts = map[string]int{}
	for _, pair := range pairs {
		counts[verdict(pair)]++
	}
	return counts
}

func comparisonRow(label string, strata []stratum, with, without armNumbers, pairs []pairVerdict, c pairing) string {
	drawn := tally(pairs, func(p pairVerdict) string { return p.Winner })
	both := tally(pairs, pairVerdict.both)
	p := permutationP(strata)
	quality, cost := mean(with.quality)-mean(without.quality), mean(with.cost)-mean(without.cost)
	return fmt.Sprintf("| %s | %d / %d / %d | %d / %d / %d | %.2f | %+.2f | %.2f | %s |\n",
		label, drawn[c.subject], drawn[c.rival], drawn[tie], both[c.subject], both[c.rival], both[tie],
		signTestP(both[c.subject], both[c.rival]), quality, p, worthIt(quality, cost, p, c.subject))
}

// pairing is one comparison of the report: the arm under test against one rival.
type pairing struct{ subject, rival string }

// pairingsOf lists the comparisons the scores can make: with/without in a 1.5.0 round, routed against the other two in a three-arm round.
func pairingsOf(scores []runScore) []pairing {
	present := map[string]bool{}
	for _, s := range scores {
		present[s.Arm] = true
	}
	out := []pairing{}
	for _, subject := range []string{"with", "routed"} {
		for _, rival := range rivalsOf[subject] {
			if present[subject] && present[rival] {
				out = append(out, pairing{subject, rival})
			}
		}
	}
	return out
}

func renderQuality(scores []runScore, data qualityData) string {
	if len(data.Runs) == 0 || len(data.Runs) != len(scores) {
		return fmt.Sprintf("\n## Qualidade\n\nSem julgamento completo (%d de %d execuções julgadas).\n", len(data.Runs), len(scores))
	}
	var means strings.Builder
	versus := map[pairing]*strings.Builder{}
	pairings := pairingsOf(scores)
	for _, c := range pairings {
		versus[c] = &strings.Builder{}
	}
	of := func(arm string, match func(string) bool) armNumbers {
		return numbersOf(scores, data.Runs, func(name, a string) bool { return match(name) && a == arm })
	}
	add := func(label string, groups map[pairing][]stratum, match func(string) bool) {
		shown := []string{}
		for _, c := range pairings {
			subject, rival := of(c.subject, match), of(c.rival, match)
			if len(subject.quality) == 0 || len(rival.quality) == 0 {
				continue
			}
			pairs := []pairVerdict{}
			for _, pair := range data.Pairs {
				if match(pair.Case) && pair.Subject == c.subject && pair.Rival == c.rival {
					pairs = append(pairs, pair)
				}
			}
			shown = append(shown, c.subject, c.rival)
			versus[c].WriteString(comparisonRow(label, groups[c], subject, rival, pairs, c))
		}
		for _, arm := range armOrder {
			if slices.Contains(shown, arm) {
				means.WriteString(of(arm, match).row(label, armWord(arm)))
			}
		}
	}
	strata := map[pairing][]stratum{}
	for _, name := range reportCases {
		one, isCase := map[pairing][]stratum{}, func(c string) bool { return c == name }
		for _, c := range pairings {
			pair := stratum{of(c.subject, isCase).quality, of(c.rival, isCase).quality}
			if len(pair.with) > 0 && len(pair.without) > 0 {
				one[c] = []stratum{pair}
				strata[c] = append(strata[c], pair)
			}
		}
		add(caseLabel(name), one, isCase)
	}
	add("Total", strata, func(string) bool { return true })
	out := fmt.Sprintf("\n## Qualidade (juiz %s, nota de 1 a 5)\n\n| Tarefa | Braço | Aprovação | Nota média ± desvio (mín a máx) | Correção | Completude | Diff | Testes | Relato | US$ por execução | Tempo por execução |\n| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n%s", data.Model, means.String())
	for _, c := range pairings {
		title, first, second := "", armWord(c.subject), armWord(c.rival)
		if c.subject != "with" {
			title = ": " + c.subject + " × " + c.rival
		}
		out += fmt.Sprintf("\n## Comparação cega aos pares%s\n\n| Tarefa | Ordem sorteada: %s / %s / empate | Nas duas ordens: %s / %s / empate | p dos pares (duas ordens) | Δ nota (%s − %s) | p da nota | Vale o custo? |\n| --- | --- | --- | --- | --- | --- | --- |\n%s",
			title, first, second, first, second, first, second, versus[c].String())
	}
	return out + judgeChecks(data) + reasons(data)
}

func judgeChecks(data qualityData) string {
	agreed, checked, positionA, decided := 0, []string{}, 0, 0
	for _, pair := range data.Pairs {
		firstArm, otherArm := pair.Subject, pair.Rival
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
	if word, ok := map[string]string{"with": "com", "without": "sem"}[arm]; ok {
		return word
	}
	return arm
}

// pairTag names the comparison of a pair, except the with/without one that every 1.5.0 report has.
func pairTag(p pairVerdict) string {
	if p.Subject == "with" {
		return ""
	}
	return " [" + p.Subject + " × " + p.Rival + "]"
}

func reasons(data qualityData) string {
	var out strings.Builder
	out.WriteString("\n## Motivos do juiz\n\n")
	for _, pair := range data.Pairs {
		first := pair.Rival
		if pair.WithIsA {
			first = pair.Subject
		}
		fmt.Fprintf(&out, "- %s rodada %d%s, duas ordens %s; na sorteada %s (A = %s): %s\n", caseLabel(pair.Case), pair.Round, pairTag(pair), armWord(pair.both()), armWord(pair.Winner),
			armWord(first), pair.Reason)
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
