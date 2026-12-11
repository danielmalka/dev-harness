package main

import (
	"fmt"
	"strings"
)

// classWeights is the real mix of the 27 requests of the calibration (440-calibracao.md): simple 37%, ask 7%, full 41%.
// Investigation (15%) has no case in the suite, so it is left out and the weights are renormalized over the classes present.
var classWeights = []struct {
	Route, Name string
	Weight      float64
}{{routeSimple, "simples", 37}, {routeAsk, "perguntar", 7}, {routeFull, "completo", 41}}

// armCost is the mean cost of one case in each arm.
type armCost struct{ routed, full float64 }

// costsByCase is the mean cost of each case both arms ran, so unequal numbers of runs do not skew the comparison.
func costsByCase(scores []runScore) map[string]armCost {
	costs := map[string]armCost{}
	cost := func(s runScore) float64 { return s.CostUSD }
	for _, name := range caseLabels {
		inCase := func(arm string) []runScore {
			return pick(scores, func(s runScore) bool { return s.Case == name && s.Arm == arm })
		}
		if routedRuns, fullRuns := inCase("routed"), inCase("full"); len(routedRuns) > 0 && len(fullRuns) > 0 {
			costs[name] = armCost{mean2(routedRuns, cost), mean2(fullRuns, cost)}
		}
	}
	return costs
}

// mixCost is the plain sum of the cases (informative: with 2 simple cases in 8 it cannot reach -20%).
func mixCost(scores []runScore) string {
	var total armCost
	for _, c := range costsByCase(scores) {
		total.routed, total.full = total.routed+c.routed, total.full+c.full
	}
	if total.full == 0 {
		return "sem braço full para comparar"
	}
	return fmt.Sprintf("%+.0f%% (US$ %.2f contra US$ %.2f, média por caso)", (total.routed/total.full-1)*100, total.routed, total.full)
}

// weightedMixCost is the cost of the real mix: the mean of each class (by the EXPECTED level of its cases, not the observed one)
// weighed by classWeights. The note names the classes and weights actually used.
func weightedMixCost(scores []runScore) (summary, note string) {
	costs := costsByCase(scores)
	var routedTotal, fullTotal, weightTotal float64
	var used []int
	for k, class := range classWeights {
		var routedSum, fullSum, n float64
		for name, c := range costs {
			if expectedRoute[name] == class.Route {
				routedSum, fullSum, n = routedSum+c.routed, fullSum+c.full, n+1
			}
		}
		if n == 0 {
			continue
		}
		routedTotal, fullTotal, weightTotal = routedTotal+class.Weight*routedSum/n, fullTotal+class.Weight*fullSum/n, weightTotal+class.Weight
		used = append(used, k)
	}
	if fullTotal == 0 {
		return "sem braço full para comparar", ""
	}
	summary = fmt.Sprintf("%+.0f%% (US$ %.2f contra US$ %.2f por pedido da mistura)", (routedTotal/fullTotal-1)*100, routedTotal/weightTotal, fullTotal/weightTotal)
	return summary, weightNote(used)
}

// weightNote says which weights were used and that investigation has no case, so the reader sees a projection and not a measure.
func weightNote(used []int) string {
	var total float64
	for _, i := range used {
		total += classWeights[i].Weight
	}
	parts := make([]string, len(used))
	for k, i := range used {
		parts[k] = fmt.Sprintf("%s %.1f%%", classWeights[i].Name, classWeights[i].Weight/total*100)
	}
	return "Custo ponderado pela mistura real da calibração (simples 37%, perguntar 7%, completo 41%), renormalizado sem investigação, que não tem caso na suíte: " +
		strings.Join(parts, ", ") + ". A classe de cada caso é a esperada, não a observada; é uma projeção, não uma medida."
}
