package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const (
	judgeParallel = 4
	tie           = "empate"
)

var allCriteria = []string{"correcao", "completude", "diff", "testes", "relato"}

type judgeOptions struct {
	Model, CheckModel string
	Sample            int
	Ask               judgeFunc // nil: only read saved judgements
}

type runQuality struct {
	Case, Arm string
	Index     int
	Scores    map[string]int
	Total     float64 // mean of the criteria that apply
	Reason    string
}

type pairVerdict struct {
	Case          string
	Round         int
	Subject       string // the arm under test: "with" (1.5.0) or "routed"
	Rival         string // what it is compared with: "without" or "full"
	WithIsA       bool   // the subject is entrega A in the drawn order
	Winner        string // the name of the winning arm, or "empate", in the drawn order
	Swapped       string // the same judge with A and B exchanged
	CheckedWinner string // second judge, only on the sample
	Reason        string
}

type qualityData struct {
	Runs    []runQuality
	Pairs   []pairVerdict
	CostUSD float64
	Model   string
	Check   string
}

func criteriaOf(name string) []string {
	if name == ambiguousCase {
		return slices.DeleteFunc(slices.Clone(allCriteria), func(c string) bool { return c == "testes" })
	}
	return allCriteria
}

func rubricSchema(criteria []string) string {
	properties := map[string]any{"motivo": map[string]string{"type": "string"}}
	for _, name := range criteria {
		properties[name] = map[string]any{"type": "integer", "minimum": 1, "maximum": 5}
	}
	raw, _ := json.Marshal(map[string]any{"type": "object", "properties": properties, "required": append(slices.Clone(criteria), "motivo")})
	return string(raw)
}

const pairSchema = `{"type":"object","properties":{"motivo":{"type":"string"},"vencedor":{"type":"string","enum":["A","B","empate"]}},"required":["motivo","vencedor"]}`

// judgePrompts holds the pt-BR judge instructions versioned in ../judge.
type judgePrompts struct{ rubric, pairwise, ambiguousNote string }

func readJudgePrompts(casesDir string) (judgePrompts, error) {
	texts := []string{}
	for _, name := range []string{"rubric.md", "pairwise.md", "ambiguous-note.md"} {
		raw, err := os.ReadFile(filepath.Join(casesDir, "..", "judge", name))
		if err != nil {
			return judgePrompts{}, err
		}
		texts = append(texts, string(raw))
	}
	return judgePrompts{texts[0], texts[1], texts[2]}, nil
}

// rivalsOf says which arms each arm under test is compared with: the routed arm against both of the others.
var rivalsOf = map[string][]string{"with": {"without"}, "routed": {"without", "full"}}

// pairKey names a pair. The with/without pair keeps the key it had in 1.5.0, so its draws and saved judgements still match.
func pairKey(name string, round int, subject, rival string) string {
	if subject == "with" && rival == "without" {
		return fmt.Sprintf("%s|%d", name, round)
	}
	return fmt.Sprintf("%s|%d|%s|%s", name, round, subject, rival)
}

func (p pairVerdict) key() string { return pairKey(p.Case, p.Round, p.Subject, p.Rival) }

// subjectIsFirst draws the A/B order from the pair's identity: random across pairs, stable on a rerun.
func subjectIsFirst(key string) bool { return sha256.Sum256([]byte("ab-order|" + key))[0]%2 == 0 }

func withIsFirst(name string, round int) bool {
	return subjectIsFirst(pairKey(name, round, "with", "without"))
}

func pairText(request string, a, b string) string {
	return fmt.Sprintf("## Pedido do usuário\n%s\n\n## Entrega A\n%s\n## Entrega B\n%s", request, a, b)
}

// both is the verdict that survives exchanging A and B: the judge favours position A (README).
func (p pairVerdict) both() string {
	if p.Winner == p.Swapped {
		return p.Winner
	}
	return tie
}

// parallel runs every job, at most judgeParallel at a time, and returns the first error.
func parallel(jobs []func() error) error {
	var wait sync.WaitGroup
	var once sync.Once
	var first error
	slots := make(chan struct{}, judgeParallel)
	for _, job := range jobs {
		wait.Add(1)
		slots <- struct{}{}
		go func(job func() error) {
			defer func() { <-slots; wait.Done() }()
			if err := job(); err != nil {
				once.Do(func() { first = err })
			}
		}(job)
	}
	wait.Wait()
	return first
}

func scoreOfRun(name string, answer json.RawMessage) (map[string]int, float64, string, error) {
	fields := map[string]any{}
	if err := json.Unmarshal(answer, &fields); err != nil {
		return nil, 0, "", err
	}
	scores, total := map[string]int{}, 0.0
	for _, criterion := range criteriaOf(name) {
		value, ok := fields[criterion].(float64)
		if !ok || value < 1 || value > 5 {
			return nil, 0, "", fmt.Errorf("criterion %s: received %v, expected 1 to 5", criterion, fields[criterion])
		}
		scores[criterion], total = int(value), total+value
	}
	reason, _ := fields["motivo"].(string)
	return scores, total / float64(len(scores)), strings.ReplaceAll(reason, "\n", " "), nil
}
