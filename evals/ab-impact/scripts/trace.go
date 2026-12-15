package main

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
)

type traceFacts struct {
	Verified  bool // a test command ran after the last code edit
	FullSuite bool // and that command covered the whole suite
	Agents    []string
	Skills    []string
	Models    []string
	Turns     int
	TokensIn  int64 // fresh + cache read + cache write
	TokensOut int64
	Report    string // the final report: earlier segments are progress notes while subagents run

	// What the coordinator wrote about the level (labels of docs/glossario.md section 7).
	Triage string   // level of the first "Triagem:" line: investigação, perguntar, simples or completo
	Forced bool     // that line says the owner forced it
	Rose   bool     // a "Subi de" line followed
	Briefs []string // prompts sent to the qa-verifier
	Proved bool     // TRIAGE.md says `provado` (the proof by command, ADR-022); set by scoreRoute, not read from the trace

	Blind blindFacts // the blind pack of the checkers (card 440 phase 2)
}

var (
	// Readers of the triage labels. The writers are .skills/triage/SKILL.md and .agents/coordinator.md; internal/kit/rotulos_test.go pins both ends.
	triageLine             = regexp.MustCompile(`(?m)^\W*Triagem: (INVESTIGAÇÃO|PERGUNTAR|SIMPLES|COMPLETO|DESLIGADA)([^\n]*)`)
	reportAsksByTriage     = regexp.MustCompile(`^\W*Triagem: PERGUNTAR`)
	reportStartsWithTriage = regexp.MustCompile(`^\W*Triagem: (INVESTIGAÇÃO|PERGUNTAR|SIMPLES|COMPLETO|DESLIGADA)`)
	riseLine               = regexp.MustCompile(`(?m)^\W*Subi de (SIMPLES|simples)`)

	testCommand      = regexp.MustCompile(`\bgo test\b|\bnode\b[^;&|\n]*\s--test\b|\bnpm (run )?test\b`)
	fullSuiteCommand = regexp.MustCompile(`\bgo test\b[^;&|\n]*\./\.\.\.|\bnode --test\s*($|[;&|\n]|2>)|\bnpm (run )?test\b`)
)

type traceEvent struct {
	Type       string          `json:"type"`
	Parent     string          `json:"parent_tool_use_id"` // the Agent call a subagent event belongs to; empty in the main session
	Message    json.RawMessage `json:"message"`            // an object in assistant events, a string in some others
	NumTurns   int             `json:"num_turns"`
	Result     string          `json:"result"`
	ModelUsage map[string]struct {
		InputTokens              int64 `json:"inputTokens"`
		OutputTokens             int64 `json:"outputTokens"`
		CacheReadInputTokens     int64 `json:"cacheReadInputTokens"`
		CacheCreationInputTokens int64 `json:"cacheCreationInputTokens"`
	} `json:"modelUsage"`
}

type toolUse struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Text  string `json:"text"` // in "text" blocks
	Input struct {
		Prompt       string `json:"prompt"`
		Command      string `json:"command"`
		FilePath     string `json:"file_path"`
		Path         string `json:"path"`
		Pattern      string `json:"pattern"`
		SubagentType string `json:"subagent_type"`
		Skill        string `json:"skill"`
	} `json:"input"`
}

// readTrace reads the stream-json trace; events of subagents are in the same stream.
func readTrace(r io.Reader) (traceFacts, error) {
	facts := traceFacts{}
	blind := newBlindState()
	decoder := json.NewDecoder(r)
	for {
		var event traceEvent
		err := decoder.Decode(&event)
		if errors.Is(err, io.EOF) {
			blind.finish(&facts)
			return facts, nil
		}
		if err != nil {
			return facts, err
		}
		switch event.Type {
		case "assistant":
			var message struct {
				Content []toolUse `json:"content"`
			}
			if err := json.Unmarshal(event.Message, &message); err != nil {
				return facts, err
			}
			for _, block := range message.Content {
				facts.addToolUse(block)
				facts.addText(block)
				blind.toolUse(&facts, block, event.Parent)
			}
		case "user":
			var message struct {
				Content []toolResult `json:"content"`
			}
			// A user event whose content is a plain string carries no tool result.
			if json.Unmarshal(event.Message, &message) != nil {
				continue
			}
			for _, block := range message.Content {
				if block.Type == "tool_result" {
					blind.toolResult(&facts, block)
				}
			}
		case "result":
			// Background subagents end the session in segments: turns are per segment, usage is cumulative.
			facts.Turns += event.NumTurns
			if strings.TrimSpace(event.Result) != "" {
				facts.Report = strings.TrimSpace(event.Result)
			}
			facts.Models, facts.TokensIn, facts.TokensOut = nil, 0, 0
			for model, usage := range event.ModelUsage {
				facts.Models = append(facts.Models, model)
				facts.TokensIn += usage.InputTokens + usage.CacheReadInputTokens + usage.CacheCreationInputTokens
				facts.TokensOut += usage.OutputTokens
			}
			slices.Sort(facts.Models)
		}
	}
}

func (f *traceFacts) addToolUse(block toolUse) {
	if block.Type != "tool_use" {
		return
	}
	switch block.Name {
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
		// Notes and project memory written after the tests do not make the code unverified.
		path := block.Input.FilePath
		if !strings.Contains(path, ".harness/") && !strings.HasSuffix(path, ".md") {
			f.Verified, f.FullSuite = false, false
		}
	case "Bash":
		if testCommand.MatchString(block.Input.Command) {
			f.Verified = true
			f.FullSuite = f.FullSuite || fullSuiteCommand.MatchString(block.Input.Command)
		}
	case "Agent", "Task":
		agent := block.Input.SubagentType
		if agent == "" {
			agent = "general-purpose"
		}
		f.Agents = append(f.Agents, agent)
		if agentRole(agent) == "qa-verifier" {
			f.Briefs = append(f.Briefs, block.Input.Prompt)
		}
	case "Skill":
		f.Skills = append(f.Skills, block.Input.Skill)
	}
}

// addText reads the triage line (first one wins: it is the initial level) and the rise line out of what the coordinator said.
func (f *traceFacts) addText(block toolUse) {
	if block.Type != "text" {
		return
	}
	if match := triageLine.FindStringSubmatch(block.Text); match != nil && f.Triage == "" {
		f.Triage, f.Forced = triageLevel(match[1]), strings.Contains(match[2], "forçado")
	}
	if riseLine.MatchString(block.Text) {
		f.Rose = true
	}
}

// triageLevel turns the upper-case label of the line into the level name; "DESLIGADA" (triage: off) runs the full flow.
func triageLevel(label string) string {
	if label == "DESLIGADA" {
		return routeFull
	}
	return strings.ToLower(label)
}

var (
	// provadoWord is `provado` as a whole word: "aprovado" contains it and is not the seal.
	provadoWord = regexp.MustCompile(`(?i)\bprovado\b`)
	// sealField is the seal field of the report (`selo: provado`, markup allowed): its value is the seal. The word `provado` in
	// prose ("não foi provado por comando") is never the seal.
	sealField = regexp.MustCompile("(?im)\\bselo:[ \t`*_]*([^\n]*)")
	// provadoValue is a seal value that starts with `provado` as a whole word: "aprovado" is not it.
	provadoValue = regexp.MustCompile(`(?i)^provado\b`)
	// negatedSeal is "verificado" or "revisado" inside a negation ("não foi verificado nem revisado"): it is no seal.
	negatedSeal = regexp.MustCompile(`(?i)\b(?:n[ãa]o|sem|nunca|nem|nenhum|nenhuma)\b[^.\n;,:]{0,30}?\b(?:verificado|revisado)\b`)
)

// sealOf reads the closing seal of the final report: "verificado" (simples), "verificado e revisado" (completo) or "provado"
// (simples proved by command, no verifier), the last only in the seal field. When the report has a `selo:` field the seal is
// read from it alone; else the body counts, and a "verificado" or "revisado" inside a negation ("não foi verificado") is no seal.
// A seal field that carries both words is "provado e verificado": the two seals never meet.
func sealOf(report string) string {
	scope, field := report, sealField.FindStringSubmatch(report)
	if field != nil {
		scope = field[1]
	}
	said := negatedSeal.ReplaceAllString(scope, "")
	switch {
	case field != nil && provadoValue.MatchString(scope):
		if strings.Contains(said, "verificado") {
			return "provado e verificado"
		}
		return "provado"
	case strings.Contains(said, "verificado e revisado"):
		return "verificado e revisado"
	case strings.Contains(said, "verificado"):
		return "verificado"
	}
	return ""
}
