package main

import (
	"math"
	"math/rand"
)

func mean(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total / float64(len(values))
}

// deviation is the sample standard deviation; zero with fewer than two values.
func deviation(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	m, squares := mean(values), 0.0
	for _, v := range values {
		squares += (v - m) * (v - m)
	}
	return math.Sqrt(squares / float64(len(values)-1))
}

type stratum struct{ with, without []float64 }

const permutations = 20000

// permutationP is the two-sided chance of a mean difference this large if the arm labels meant nothing.
// Labels are shuffled only inside a stratum (a task). The seed is fixed so a report can be rebuilt.
func permutationP(strata []stratum) float64 {
	difference := func(groups []stratum) float64 {
		with, without := []float64{}, []float64{}
		for _, g := range groups {
			with, without = append(with, g.with...), append(without, g.without...)
		}
		return mean(with) - mean(without)
	}
	observed := math.Abs(difference(strata))
	random := rand.New(rand.NewSource(1))
	extreme := 0
	for range permutations {
		shuffled := make([]stratum, len(strata))
		for i, g := range strata {
			all := append(append([]float64{}, g.with...), g.without...)
			random.Shuffle(len(all), func(a, b int) { all[a], all[b] = all[b], all[a] })
			shuffled[i] = stratum{all[:len(g.with)], all[len(g.with):]}
		}
		if math.Abs(difference(shuffled)) >= observed-1e-9 {
			extreme++
		}
	}
	return float64(extreme) / permutations
}

// signTestP is the exact two-sided sign test over decided pairs (ties left out).
func signTestP(wins, losses int) float64 {
	n := wins + losses
	if n == 0 {
		return 1
	}
	tail, choose := 0.0, 1.0
	for k := 0; k <= min(wins, losses); k++ {
		tail += choose
		choose = choose * float64(n-k) / float64(k+1)
	}
	return math.Min(1, 2*tail/math.Pow(2, float64(n)))
}
