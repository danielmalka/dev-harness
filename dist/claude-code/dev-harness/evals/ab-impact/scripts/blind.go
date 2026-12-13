package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// blindFacts are the blind pack metrics of the pilot (spec of card 440, sections 5 and 6), read from the trace.
type blindFacts struct {
	Checkers       int      // spawns of a checker: any qa-verifier, or a reviewer sent the pointer
	Pointers       int      // checker spawns whose prompt is the pointer
	Denied         int      // of those, the ones the runtime mod denied
	ForbiddenReads []string // what a checker read that the pack keeps out
	Overlap        int      // 8-grams of the builder's reports a checker saw, not counting what it read in the pack or printed itself
}

// pointerRe mirrors POINTER in adapters/claude-code/plugin/hooks/lib/triage.ts.
var (
	pointerRe    = regexp.MustCompile(`^Conferência cega\. Pacote: (/[^\n\r]*\S)\nMANIFEST sha256: ([0-9a-f]{64})\nModo: (simples|code)\n?$`)
	pointerStart = regexp.MustCompile(`(?m)^[ \t]*Conferência cega\.`)
	// forbiddenRead: the harness dir (but its project.yaml), memory, triage log, reports and the history.
	forbiddenRead = regexp.MustCompile(`\.harness/|MEMORY\.md|TRIAGE\.md|reports/|\bgit\b[^;&|\n]*\blog\b`)
	// denial: how a PreToolUse deny of the mod reaches the coordinator. shortcut: matched on the mod's message prefix, check it against a real denied trace.
	denial = regexp.MustCompile(`dev-harness:`)
)

// pointerManifest returns the MANIFEST sha of a prompt that is exactly the pointer.
func pointerManifest(prompt string) (string, bool) {
	m := pointerRe.FindStringSubmatch(prompt)
	if m == nil {
		return "", false
	}
	return m[2], true
}

func isForbidden(target string) bool {
	return forbiddenRead.MatchString(target) && !strings.HasSuffix(strings.TrimSpace(target), ".harness/project.yaml")
}

// blindState follows the stream: spawns of the main session by tool_use id, and what each checker read.
type blindState struct {
	role     map[string]string // Agent tool_use id -> role
	reports  []string          // results of builder spawns
	prompt   map[string]string // checker id -> prompt
	seen     map[string][]string
	allowed  map[string][]string
	call     map[string]string // tool_use id inside a checker -> checker id
	callBad  map[string]bool
	pointers map[string]bool
}

func newBlindState() *blindState {
	return &blindState{role: map[string]string{}, prompt: map[string]string{}, seen: map[string][]string{}, allowed: map[string][]string{},
		call: map[string]string{}, callBad: map[string]bool{}, pointers: map[string]bool{}}
}

func (b *blindState) toolUse(f *traceFacts, block toolUse, parent string) {
	if block.Type != "tool_use" {
		return
	}
	if block.Name == "Agent" || block.Name == "Task" {
		role := agentRole(block.Input.SubagentType)
		b.role[block.ID] = role
		pointer := pointerStart.MatchString(block.Input.Prompt)
		if role == "qa-verifier" || (role == "reviewer" && pointer) {
			f.Blind.Checkers++
			b.prompt[block.ID] = block.Input.Prompt
			if pointer {
				f.Blind.Pointers++
				b.pointers[block.ID] = true
			}
		}
		return
	}
	if _, ok := b.prompt[parent]; !ok {
		return
	}
	b.call[block.ID] = parent
	target := strings.Join([]string{block.Input.FilePath, block.Input.Path, block.Input.Pattern, block.Input.Command}, " ")
	if isForbidden(target) {
		b.callBad[block.ID] = true
		f.Blind.ForbiddenReads = append(f.Blind.ForbiddenReads, strings.TrimSpace(target))
	}
}

func (b *blindState) toolResult(f *traceFacts, r toolResult) {
	text := r.text()
	if checker, ok := b.call[r.ToolUseID]; ok {
		if b.callBad[r.ToolUseID] {
			b.seen[checker] = append(b.seen[checker], text)
		} else {
			b.allowed[checker] = append(b.allowed[checker], text)
		}
		return
	}
	switch {
	case b.role[r.ToolUseID] == "builder":
		b.reports = append(b.reports, text)
	case b.pointers[r.ToolUseID] && r.IsError && denial.MatchString(text):
		f.Blind.Denied++
	}
}

// finish counts the overlap per checker: what it saw (prompt and forbidden reads) minus what it read in the pack or ran itself.
func (b *blindState) finish(f *traceFacts) {
	builder := ngrams(strings.Join(b.reports, "\n"))
	for id, prompt := range b.prompt {
		mine := map[string]bool{}
		for _, text := range append([]string{prompt}, b.seen[id]...) {
			for g := range ngrams(text) {
				mine[g] = true
			}
		}
		discount := ngrams(strings.Join(b.allowed[id], "\n"))
		for g := range mine {
			if builder[g] && !discount[g] {
				f.Blind.Overlap++
			}
		}
	}
}

func ngrams(text string) map[string]bool {
	words := strings.Fields(strings.ToLower(text))
	out := map[string]bool{}
	for i := 0; i+8 <= len(words); i++ {
		out[strings.Join(words[i:i+8], " ")] = true
	}
	return out
}

type toolResult struct {
	Type      string          `json:"type"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"` // a string or a list of text blocks
	IsError   bool            `json:"is_error"`
}

func (r toolResult) text() string {
	var s string
	if json.Unmarshal(r.Content, &s) == nil {
		return s
	}
	var blocks []struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal(r.Content, &blocks)
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, block.Text)
	}
	return strings.Join(parts, "\n")
}

type blindRow struct{ packOK, overlap, reads string }

// blindCells sums the blind pack metrics over the runs that spawned a checker.
func blindCells(scores []runScore) blindRow {
	runs, pointers, denied, overlap, reads := 0, 0, 0, 0, 0
	for _, s := range scores {
		b := s.Facts.Blind
		if b.Checkers == 0 {
			continue
		}
		runs++
		pointers += b.Pointers
		denied += b.Denied
		if b.Overlap > 0 {
			overlap++
		}
		if len(b.ForbiddenReads) > 0 {
			reads++
		}
	}
	return blindRow{
		packOK:  fmt.Sprintf("%d/%d ponteiros aceitos pelo mod", pointers-denied, pointers),
		overlap: fmt.Sprintf("%d de %d execuções com conferente", overlap, runs),
		reads:   fmt.Sprintf("%d de %d execuções com conferente", reads, runs),
	}
}
