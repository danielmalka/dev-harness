package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const judgeTimeout = 5 * time.Minute

type judgeRequest struct {
	Model, System, Prompt, Schema string
}

type judgeAnswer struct {
	Key     string          `json:"key"` // hash of the request: a changed rubric or run is judged again
	CostUSD float64         `json:"costUsd"`
	Answer  json.RawMessage `json:"answer"`
}

type judgeFunc func(judgeRequest) (judgeAnswer, error)

func (r judgeRequest) key() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(r.Model+"\x00"+r.System+"\x00"+r.Prompt+"\x00"+r.Schema)))
}

// cliJudge asks the model through the logged-in CLI, with every customization and tool off, from an empty directory.
func cliJudge(request judgeRequest) (judgeAnswer, error) {
	empty, err := os.MkdirTemp("", "ab-judge-")
	if err != nil {
		return judgeAnswer{}, err
	}
	defer os.RemoveAll(empty)
	ctx, cancel := context.WithTimeout(context.Background(), judgeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "-p", "--safe-mode", "--model", request.Model, "--system-prompt", request.System,
		"--tools", "", "--strict-mcp-config", "--no-session-persistence", "--output-format", "json", "--json-schema", request.Schema)
	cmd.Dir, cmd.Env, cmd.Stdin = empty, cleanEnv(os.Environ()), strings.NewReader(request.Prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	var reply struct {
		IsError          bool            `json:"is_error"`
		TotalCostUSD     float64         `json:"total_cost_usd"`
		StructuredOutput json.RawMessage `json:"structured_output"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &reply); err != nil || runErr != nil || reply.IsError || len(reply.StructuredOutput) == 0 {
		return judgeAnswer{}, fmt.Errorf("judge %s gave no structured answer (%v): %.600s %.300s", request.Model, runErr, stdout.String(), stderr.String())
	}
	return judgeAnswer{Key: request.key(), CostUSD: reply.TotalCostUSD, Answer: reply.StructuredOutput}, nil
}

// cachedJudge returns the saved answer in file when it matches the request, and otherwise asks and saves.
// With a nil ask it only reads: found is false when there is no matching answer.
func cachedJudge(file string, request judgeRequest, ask judgeFunc) (answer judgeAnswer, found bool, err error) {
	if raw, err := os.ReadFile(file); err == nil {
		if json.Unmarshal(raw, &answer) == nil && answer.Key == request.key() {
			return answer, true, nil
		}
	}
	if ask == nil {
		return judgeAnswer{}, false, nil
	}
	if answer, err = ask(request); err != nil {
		return answer, false, err
	}
	raw, err := json.MarshalIndent(answer, "", "  ")
	if err != nil {
		return answer, false, err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return answer, false, err
	}
	return answer, true, os.WriteFile(file, raw, 0o644)
}
