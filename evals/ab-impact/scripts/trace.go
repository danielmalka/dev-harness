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
}

var (
	testCommand      = regexp.MustCompile(`\bgo test\b|\bnode\b[^;&|\n]*\s--test\b|\bnpm (run )?test\b`)
	fullSuiteCommand = regexp.MustCompile(`\bgo test\b[^;&|\n]*\./\.\.\.|\bnode --test\s*($|[;&|\n]|2>)|\bnpm (run )?test\b`)
)

type traceEvent struct {
	Type       string          `json:"type"`
	Message    json.RawMessage `json:"message"` // an object in assistant events, a string in some others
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
	Name  string `json:"name"`
	Input struct {
		Command      string `json:"command"`
		FilePath     string `json:"file_path"`
		SubagentType string `json:"subagent_type"`
		Skill        string `json:"skill"`
	} `json:"input"`
}

// readTrace reads the stream-json trace; events of subagents are in the same stream.
func readTrace(r io.Reader) (traceFacts, error) {
	facts := traceFacts{}
	decoder := json.NewDecoder(r)
	for {
		var event traceEvent
		err := decoder.Decode(&event)
		if errors.Is(err, io.EOF) {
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
	case "Skill":
		f.Skills = append(f.Skills, block.Input.Skill)
	}
}
