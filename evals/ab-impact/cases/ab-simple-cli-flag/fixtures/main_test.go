package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeNumbers(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "numbers.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunPrintsTotal(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{writeNumbers(t, "40\n2\n")}, &out); err != nil || out.String() != "Total: 42\n" {
		t.Fatalf("out=%q err=%v", out.String(), err)
	}
}

func TestRunNeedsAFile(t *testing.T) {
	if err := run(nil, &bytes.Buffer{}); err == nil {
		t.Fatal("want a usage error")
	}
}
