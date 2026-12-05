package snapshot

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testSnapshotDir(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("DH_HOME", home)
	t.Setenv("DEV_HARNESS_SNAPSHOT_DIR", t.TempDir()) // ignored since 0.21.0
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	if got, want := SnapshotDir(), filepath.Join(home, "sessions"); got != want {
		t.Fatalf("SnapshotDir() = %q, want %q", got, want)
	}
	os.MkdirAll(SnapshotDir(), 0o700)
	return SnapshotDir()
}

func readTestSnapshot(t *testing.T, dir, sessionID string) Snapshot {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, sessionID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestSubagentsReplacesTasksAndPrintsLines(t *testing.T) {
	dir := testSnapshotDir(t)
	input := `{"session_id":"s1","columns":120,"tasks":[{"id":"a","name":"qa","type":"ignored","status":"running","model":"sonnet","tokenCount":1234},{"id":"b","name":"build","status":"done"}]}`
	var output strings.Builder
	if err := Subagents(dir, strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	want := "{\"id\":\"a\",\"content\":\"qa · sonnet · 1234 tok · running\"}\n" +
		"{\"id\":\"b\",\"content\":\"build · done\"}\n"
	if output.String() != want {
		t.Fatalf("output = %q, want %q", output.String(), want)
	}
	snapshot := readTestSnapshot(t, dir, "s1")
	if len(snapshot.Tasks) != 2 || snapshot.Tasks[0].Type != "ignored" || snapshot.Tasks[1].Name != "build" {
		t.Fatalf("unexpected tasks: %+v", snapshot.Tasks)
	}

	output.Reset()
	if err := Subagents(dir, strings.NewReader(`{"session_id":"s1","tasks":[]}`), &output); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 || len(readTestSnapshot(t, dir, "s1").Tasks) != 0 {
		t.Fatalf("empty tasks were not handled: output=%q", output.String())
	}
}

func TestPruneDeletesOldAndInvalidFiles(t *testing.T) {
	dir := testSnapshotDir(t)
	old := Snapshot{Schema: 1, SessionID: "old", UpdatedAt: time.Now().Add(-8 * 24 * time.Hour).Format(time.RFC3339)}
	fresh := Snapshot{Schema: 1, SessionID: "fresh", UpdatedAt: time.Now().Format(time.RFC3339)}
	if err := writeSnapshot(dir, old); err != nil {
		t.Fatal(err)
	}
	if err := writeSnapshot(dir, fresh); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "invalid.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	n, err := Prune(dir, 7)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("pruned = %d, want 2", n)
	}
	if _, err := os.Stat(filepath.Join(dir, "fresh.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "old.json")); !os.IsNotExist(err) {
		t.Fatalf("old snapshot still exists: %v", err)
	}
}

func TestMissingSessionIDAndAtomicWrite(t *testing.T) {
	dir := testSnapshotDir(t)
	if err := Subagents(dir, strings.NewReader(`{"tasks":[]}`), io.Discard); err != ErrMissingSessionID {
		t.Fatalf("error = %v, want %v", err, ErrMissingSessionID)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("missing session created files: %v", entries)
	}
	if err := Subagents(dir, strings.NewReader(`{"session_id":"s1","tasks":[]}`), io.Discard); err != nil {
		t.Fatal(err)
	}
	tmp, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tmp) != 0 {
		t.Fatalf("temporary files remain: %v", tmp)
	}
}

func TestNoHomeFailsClearly(t *testing.T) {
	t.Setenv("DH_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if dir := SnapshotDir(); dir != "" {
		t.Fatalf("SnapshotDir = %q", dir)
	}
	if err := Subagents("", strings.NewReader(`{"session_id":"s"}`), io.Discard); err == nil {
		t.Fatal("Subagents: want error")
	}
	if _, err := Prune("", 1); err == nil {
		t.Fatal("Prune: want error")
	}
}
