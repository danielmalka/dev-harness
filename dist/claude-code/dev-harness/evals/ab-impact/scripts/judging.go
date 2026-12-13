package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type judging struct {
	casesDir, outDir string
	options          judgeOptions
	prompts          judgePrompts
	texts            map[string]string // run id -> solutionText

	lock sync.Mutex
	data qualityData
}

// judgeQuality scores every run and compares each with/without pair of the same round.
func judgeQuality(casesDir, outDir string, scores []runScore, options judgeOptions) (qualityData, error) {
	prompts, err := readJudgePrompts(casesDir)
	if err != nil {
		return qualityData{}, err
	}
	j := &judging{casesDir: casesDir, outDir: outDir, options: options, prompts: prompts, texts: map[string]string{}}
	j.data.Model, j.data.Check = options.Model, options.CheckModel
	runs, pairs := []func() error{}, []func() error{}
	byID := map[string]runScore{}
	for _, score := range scores {
		byID[score.id()] = score
	}
	for _, score := range scores {
		if j.texts[score.id()], err = solutionText(filepath.Join(casesDir, score.Case), outDir, score); err != nil {
			return j.data, err
		}
		runs = append(runs, func() error { return j.rubric(score) })
		for _, rival := range rivalsOf[score.Arm] {
			if other, paired := byID[runID(score.Case, rival, score.Index)]; paired {
				pairs = append(pairs, func() error { return j.pair(score, other, options.Model) })
			}
		}
	}
	if err := parallel(append(runs, pairs...)); err != nil {
		return j.data, err
	}
	slices.SortFunc(j.data.Runs, func(a, b runQuality) int {
		return cmp.Or(strings.Compare(a.Case, b.Case), strings.Compare(a.Arm, b.Arm), a.Index-b.Index)
	})
	slices.SortFunc(j.data.Pairs, func(a, b pairVerdict) int {
		return cmp.Or(strings.Compare(a.Case, b.Case), a.Round-b.Round, strings.Compare(a.Rival, b.Rival))
	})
	return j.data, j.check(byID)
}

func (j *judging) request(name, model, system, schema, body string) judgeRequest {
	if name == ambiguousCase {
		system += "\n" + j.prompts.ambiguousNote
	}
	return judgeRequest{Model: model, System: system, Schema: schema, Prompt: body}
}

func (j *judging) ask(file, model string, request judgeRequest) (judgeAnswer, bool, error) {
	answer, found, err := cachedJudge(filepath.Join(j.outDir, "judge", model, file), request, j.options.Ask)
	if found {
		j.lock.Lock()
		j.data.CostUSD += answer.CostUSD
		j.lock.Unlock()
	}
	return answer, found, err
}

func (j *judging) rubric(score runScore) error {
	text, err := requestText(filepath.Join(j.casesDir, score.Case))
	if err != nil {
		return err
	}
	criteria := criteriaOf(score.Case)
	body := fmt.Sprintf("## Pedido do usuário\n%s\n\nCritérios a pontuar: %s.\n\n## Entrega\n%s", text, strings.Join(criteria, ", "), j.texts[score.id()])
	answer, found, err := j.ask("rubric-"+score.id()+".json", j.options.Model,
		j.request(score.Case, j.options.Model, j.prompts.rubric, rubricSchema(criteria), body))
	if err != nil || !found {
		return err
	}
	quality := runQuality{Case: score.Case, Arm: score.Arm, Index: score.Index}
	if quality.Scores, quality.Total, quality.Reason, err = scoreOfRun(score.Case, answer.Answer); err != nil {
		return fmt.Errorf("rubric of %s: %w", score.id(), err)
	}
	j.lock.Lock()
	defer j.lock.Unlock()
	j.data.Runs = append(j.data.Runs, quality)
	return nil
}

// compare returns the winning arm according to model; found is false when it was never judged.
func (j *judging) compare(with, without runScore, model string, swapped bool) (verdict pairVerdict, found bool, err error) {
	verdict = pairVerdict{Case: with.Case, Round: with.Index, Subject: with.Arm, Rival: without.Arm}
	verdict.WithIsA = subjectIsFirst(verdict.key())
	first, second := j.texts[with.id()], j.texts[without.id()]
	arms := map[string]string{"A": with.Arm, "B": without.Arm, tie: tie}
	if verdict.WithIsA == swapped {
		first, second = second, first
		arms["A"], arms["B"] = without.Arm, with.Arm
	}
	text, err := requestText(filepath.Join(j.casesDir, with.Case))
	if err != nil {
		return verdict, false, err
	}
	file := fmt.Sprintf("pair-%s-%d%s%s.json", with.Case, with.Index, pairSuffix(verdict), map[bool]string{true: "-swapped"}[swapped])
	answer, found, err := j.ask(file, model, j.request(with.Case, model, j.prompts.pairwise, pairSchema, pairText(text, first, second)))
	if err != nil || !found {
		return verdict, found, err
	}
	var reply struct {
		Winner string `json:"vencedor"`
		Reason string `json:"motivo"`
	}
	if err := json.Unmarshal(answer.Answer, &reply); err != nil || arms[reply.Winner] == "" {
		return verdict, false, fmt.Errorf("pair %s: received %s, expected vencedor A, B or empate", file, answer.Answer)
	}
	verdict.Winner, verdict.Reason = arms[reply.Winner], strings.ReplaceAll(reply.Reason, "\n", " ")
	return verdict, true, nil
}

// pairSuffix keeps the file name of the with/without pair as it was, and tells the new pairs apart.
func pairSuffix(p pairVerdict) string {
	if p.Subject == "with" && p.Rival == "without" {
		return ""
	}
	return "-" + p.Subject + "-" + p.Rival
}

func (j *judging) pair(with, without runScore, model string) error {
	verdict, found, err := j.compare(with, without, model, false)
	if err != nil || !found {
		return err
	}
	other, found, err := j.compare(with, without, model, true)
	if err != nil || !found {
		return err
	}
	verdict.Swapped = other.Winner
	j.lock.Lock()
	defer j.lock.Unlock()
	j.data.Pairs = append(j.data.Pairs, verdict)
	return nil
}

// samplePairs picks size pairs by a stable draw, spread over the cases before repeating one.
func samplePairs(pairs []pairVerdict, size int) []int {
	draw := func(i int) string {
		return fmt.Sprintf("%x", sha256.Sum256([]byte("ab-sample|"+pairs[i].key())))
	}
	order := make([]int, len(pairs))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return strings.Compare(draw(a), draw(b)) })
	seen := map[string]int{}
	turn := map[int]int{}
	for _, i := range order {
		turn[i] = seen[pairs[i].Case]
		seen[pairs[i].Case]++
	}
	slices.SortStableFunc(order, func(a, b int) int { return turn[a] - turn[b] })
	return order[:min(size, len(order))]
}

// check judges a sample of pairs again with the second model, in the same A/B order.
func (j *judging) check(byID map[string]runScore) error {
	if j.options.CheckModel == "" {
		return nil
	}
	jobs := []func() error{}
	for _, i := range samplePairs(j.data.Pairs, j.options.Sample) {
		pair := j.data.Pairs[i]
		jobs = append(jobs, func() error {
			verdict, found, err := j.compare(byID[runID(pair.Case, pair.Subject, pair.Round)], byID[runID(pair.Case, pair.Rival, pair.Round)], j.options.CheckModel, false)
			if found {
				j.data.Pairs[i].CheckedWinner = verdict.Winner // each job owns one index
			}
			return err
		})
	}
	return parallel(jobs)
}
