package snapshot

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/danielmalka/dev-harness/internal/harness"
)

var ErrMissingSessionID = errors.New("session_id ausente")
var errNoHome = errors.New("não foi possível determinar a pasta do harness: defina DH_HOME, HOME ou USERPROFILE")

type Snapshot struct {
	Schema      int             `json:"schema"`
	SessionID   string          `json:"session_id"`
	SessionName string          `json:"session_name,omitempty"`
	CWD         string          `json:"cwd,omitempty"`
	Agent       string          `json:"agent,omitempty"`
	Model       *Model          `json:"model,omitempty"`
	State       string          `json:"state,omitempty"`
	StartedAt   string          `json:"started_at,omitempty"`
	UpdatedAt   string          `json:"updated_at,omitempty"`
	Cost        *Cost           `json:"cost,omitempty"`
	Context     *Context        `json:"context,omitempty"`
	RateLimits  json.RawMessage `json:"rate_limits,omitempty"`
	Tasks       []Task          `json:"tasks,omitempty"`
	Events      []EventRecord   `json:"events,omitempty"`

	// Extra carries top-level fields this writer does not know (activity, activity_at, future mod fields) through rewrites.
	Extra map[string]json.RawMessage `json:"-"`
}

var knownKeys = map[string]bool{"schema": true, "session_id": true, "session_name": true, "cwd": true, "agent": true,
	"model": true, "state": true, "started_at": true, "updated_at": true, "cost": true, "context": true,
	"rate_limits": true, "tasks": true, "events": true}

type Model struct {
	ID          string `json:"id,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
}

type Cost struct {
	TotalCostUSD    float64 `json:"total_cost_usd,omitempty"`
	TotalDurationMS int64   `json:"total_duration_ms,omitempty"`
}

type Context struct {
	UsedPercentage    float64 `json:"used_percentage,omitempty"`
	ContextWindowSize int64   `json:"context_window_size,omitempty"`
	InputTokens       int64   `json:"input_tokens,omitempty"`
	OutputTokens      int64   `json:"output_tokens,omitempty"`
}

type Task struct {
	ID                string `json:"id,omitempty"`
	Name              string `json:"name,omitempty"`
	Type              string `json:"type,omitempty"`
	Status            string `json:"status,omitempty"`
	Model             string `json:"model,omitempty"`
	Effort            string `json:"effort,omitempty"`
	TokenCount        int64  `json:"tokenCount,omitempty"`
	ContextWindowSize int64  `json:"contextWindowSize,omitempty"`
	StartTime         string `json:"startTime,omitempty"`
}

type EventRecord struct {
	At        string `json:"at,omitempty"`
	Event     string `json:"event,omitempty"`
	AgentType string `json:"agent_type,omitempty"`
	AgentID   string `json:"agent_id,omitempty"`
}

type taskInput struct {
	ID                *string `json:"id"`
	Name              *string `json:"name"`
	Type              *string `json:"type"`
	Status            *string `json:"status"`
	Description       *string `json:"description"`
	Label             *string `json:"label"`
	StartTime         *string `json:"startTime"`
	Model             *string `json:"model"`
	Effort            *string `json:"effort"`
	ContextWindowSize *int64  `json:"contextWindowSize"`
	TokenCount        *int64  `json:"tokenCount"`
}

type subagentsInput struct {
	SessionID string       `json:"session_id"`
	Tasks     *[]taskInput `json:"tasks"`
}

type outputTask struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

func Subagents(dir string, r io.Reader, w io.Writer) error {
	if dir == "" {
		return errNoHome
	}
	var input subagentsInput
	if err := decodeJSON(r, &input); err != nil {
		return err
	}
	if input.SessionID == "" {
		return ErrMissingSessionID
	}
	snapshot, _, err := loadSnapshot(dir, input.SessionID)
	if err != nil {
		return err
	}
	if input.Tasks == nil {
		snapshot.Tasks = nil
	} else {
		snapshot.Tasks = make([]Task, 0, len(*input.Tasks))
		for _, source := range *input.Tasks {
			task := taskFromInput(source)
			snapshot.Tasks = append(snapshot.Tasks, task)
			content := taskContent(source)
			line, err := json.Marshal(outputTask{ID: task.ID, Content: content})
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintln(w, string(line)); err != nil {
				return err
			}
		}
	}
	if snapshot.Schema == 0 {
		snapshot.Schema = 1
	}
	snapshot.UpdatedAt = timestamp()
	return writeSnapshot(dir, *snapshot)
}

func Prune(dir string, days int) (int, error) {
	if dir == "" {
		return 0, errNoHome
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	pruned := 0
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, readErr := os.ReadFile(path)
		var snapshot Snapshot
		parseErr := readErr
		old := false
		if parseErr == nil {
			parseErr = json.Unmarshal(data, &snapshot)
			if parseErr == nil {
				if snapshot.UpdatedAt == "" {
					parseErr = errors.New("updated_at ausente")
				} else {
					var updatedAt time.Time
					updatedAt, parseErr = time.Parse(time.RFC3339, snapshot.UpdatedAt)
					if parseErr == nil {
						old = updatedAt.Before(cutoff)
					}
					if parseErr == nil && !old {
						continue
					}
				}
			}
		}
		if parseErr != nil || old {
			if err := os.Remove(path); err != nil {
				return pruned, err
			}
			pruned++
		}
	}
	return pruned, nil
}

// SnapshotDir is <home>/sessions; DH_HOME is the only control (PRD-014 R10).
func SnapshotDir() string { return harness.SessionsDir() }

func decodeJSON(r io.Reader, dst any) error {
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("a entrada tem mais de um valor JSON")
		}
		return err
	}
	return nil
}

func loadSnapshot(dir, sessionID string) (*Snapshot, bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, sessionID+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return &Snapshot{Schema: 1, SessionID: sessionID}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, false, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, false, err
	}
	for k, v := range all {
		if !knownKeys[k] {
			if snapshot.Extra == nil {
				snapshot.Extra = map[string]json.RawMessage{}
			}
			snapshot.Extra[k] = v
		}
	}
	if snapshot.SessionID == "" {
		snapshot.SessionID = sessionID
	}
	return &snapshot, true, nil
}

func writeSnapshot(dir string, snapshot Snapshot) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	if len(snapshot.Extra) > 0 {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		for k, v := range snapshot.Extra {
			m[k] = v
		}
		if data, err = json.Marshal(m); err != nil {
			return err
		}
	}
	data = append(data, '\n')
	temporary, err := os.CreateTemp(dir, ".snapshot-*.tmp")
	if err != nil {
		return err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if err := temporary.Chmod(0600); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryName, filepath.Join(dir, snapshot.SessionID+".json"))
}

func timestamp() string {
	return time.Now().Format(time.RFC3339)
}
