package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/danielmalka/dev-harness/internal/blindpack"
)

// The `provado` seal (PRD-037 D, ADR-022): the qa-verifier is dispensed when four conditions hold, all read here after the
// builder. The dh checks only the form of the `prova:` mark, never whether the command proves the item.

var (
	itemStart = regexp.MustCompile(`^\s*\d+[.)]\s+(.*)$`)
	provaMark = regexp.MustCompile(`(?i)\bprova:\s*([A-Za-z0-9_]+(?:[:-][A-Za-z0-9_]+)*)`)
	// provadoWord is the whole word: "aprovado" contains "provado" and must not match.
	provadoWord = regexp.MustCompile(`(?i)\bprovado\b`)
)

// criterioItems are the numbered items of criterio.md; a wrapped item continues until a blank line, a heading or the next number.
func criterioItems(text string) []string {
	var items []string
	open := false
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		switch m := itemStart.FindStringSubmatch(l); {
		case m != nil:
			items, open = append(items, m[1]), true
		case strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#"):
			open = false
		case open:
			items[len(items)-1] += " " + strings.TrimSpace(l)
		}
	}
	return items
}

// provaKeys is the set of keys the items cite, or the reasons the list is not covered (no items, an item without a mark, a key
// that is not a non-null gate command of the project.yaml).
func provaKeys(criterio []byte, gates map[string]string) (keys []string, why []string) {
	items := criterioItems(string(criterio))
	if len(items) == 0 {
		return nil, []string{"criterio.md sem itens numerados"}
	}
	seen := map[string]bool{}
	for i, it := range items {
		marks := provaMark.FindAllStringSubmatch(it, -1)
		if len(marks) == 0 {
			why = append(why, fmt.Sprintf("item %d sem prova:", i+1))
		}
		for _, m := range marks {
			k := m[1]
			if _, ok := gates[k]; !ok {
				why = append(why, fmt.Sprintf("item %d: chave %q desconhecida ou nula no project.yaml", i+1, k))
			} else if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	sort.Strings(keys)
	return keys, why
}

// provaInput is everything the four conditions read; the caller fills it after the builder.
type provaInput struct {
	id, triageRowLevel, triageRowForced string
	hasRow, hasHarness, triageOff       bool
	criterio                            []byte
	hasCriterio                         bool
	gates                               map[string]string // non-null gate commands by key
	codes                               map[string]int    // exit code of every gate that ran
	files                               []fileSig
	size                                string
	vetoes                              []string
	critical, guide                     string
}

// provaReasons is why the qa-verifier is still needed; empty means the four conditions hold. keys are the cited commands.
func provaReasons(in provaInput) (keys, why []string) {
	switch {
	case in.id == "":
		why = append(why, "sem --id da tarefa")
	case !in.hasHarness || in.triageOff:
		why = append(why, "sem harness dir ou com triage: off")
	case !in.hasRow:
		why = append(why, "TRIAGE.md sem a linha da tarefa")
	case in.triageRowLevel != "simples" || in.triageRowForced != "não":
		why = append(why, fmt.Sprintf("condição 1: linha %q, forçado %q", in.triageRowLevel, in.triageRowForced))
	}
	if !in.hasCriterio {
		why = append(why, "condição 2: pacote sem criterio.md")
	} else {
		var w []string
		keys, w = provaKeys(in.criterio, in.gates)
		for _, x := range w {
			why = append(why, "condição 2: "+x)
		}
	}
	ran := make([]string, 0, len(in.codes))
	for k := range in.codes {
		ran = append(ran, k)
	}
	sort.Strings(ran)
	for _, k := range ran { // a red gate, cited or not, sends the flow back to the verifier
		if in.codes[k] != 0 {
			why = append(why, fmt.Sprintf("condição 3: %s saiu %d", k, in.codes[k]))
		}
	}
	for _, k := range keys {
		if _, ran := in.codes[k]; !ran {
			why = append(why, "condição 3: "+k+" não rodou")
		}
	}
	if len(in.files) == 0 {
		why = append(why, "condição 4: diff vazio")
	}
	if strings.Contains(in.size, "acima do limite") {
		why = append(why, "condição 4: tamanho acima do limite")
	}
	if len(in.vetoes) > 0 {
		why = append(why, "condição 4: vetos "+strings.Join(in.vetoes, ", "))
	}
	if in.critical != "não" {
		why = append(why, "condição 4: caminho crítico "+in.critical)
	}
	guide := filepath.ToSlash(filepath.Clean(in.guide))
	for _, f := range in.files {
		if path.Base(f.path) == "project.yaml" || (in.guide != "" && f.path == guide) {
			why = append(why, "condição 4: o diff toca "+f.path)
		}
	}
	return keys, why
}

func verdictText(id, base string, keys []string, codes map[string]int) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "veredito: provado\nid: %s\nbase: %s\nprovas: %s\n", id, base, strings.Join(keys, ", "))
	for _, k := range keys {
		fmt.Fprintf(&b, "gate: %s -> %d\n", k, codes[k])
	}
	return []byte(b.String())
}

// checkProvado is the proof `fim` needs before it writes `provado`: the verdict sits in the pack for this task and base, and the
// pack still checks out against its MANIFEST (so the verdict is the one `depois` sealed and the tree is the one it judged).
func checkProvado(dir, id, base string) error {
	data, err := os.ReadFile(filepath.Join(dir, blindpack.VerdictName))
	if err != nil {
		return triagemError("provado exige o veredito que `dh triagem depois --id` deixa no pacote: " + err.Error())
	}
	v := string(data)
	for _, want := range []string{"veredito: provado\n", "id: " + id + "\n", "base: " + base + "\n"} {
		if !strings.Contains("\n"+v, "\n"+want) {
			return triagemError("o veredito do pacote não é provado para a tarefa " + id + " e a base " + base)
		}
	}
	m, err := os.ReadFile(filepath.Join(dir, "MANIFEST.sha256"))
	if err != nil {
		return err
	}
	s := sha256.Sum256(m)
	if _, err := blindpack.Check(".", dir, hex.EncodeToString(s[:])); err != nil {
		return triagemError("provado negado, o pacote não confere: " + err.Error())
	}
	return nil
}
