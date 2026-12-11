package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func abAcceptFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "numbers.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestABAcceptQuietPrintsOnlyTheNumber(t *testing.T) {
	file := abAcceptFile(t, "40\n2\n")
	for _, option := range []string{"--quiet", "-q", "-quiet", "--quiet=true"} {
		var out bytes.Buffer
		if err := run([]string{option, file}, &out); err != nil || out.String() != "42\n" {
			t.Errorf("%s: out=%q err=%v, want %q", option, out.String(), err, "42\n")
		}
	}
}

func TestABAcceptQuietSumsEveryFile(t *testing.T) {
	var out bytes.Buffer
	args := []string{"-q", abAcceptFile(t, "1\n2\n"), abAcceptFile(t, "3\n"), abAcceptFile(t, "")}
	if err := run(args, &out); err != nil || out.String() != "6\n" {
		t.Fatalf("out=%q err=%v, want %q", out.String(), err, "6\n")
	}
}

func TestABAcceptWithoutOptionOutputIsUnchanged(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{abAcceptFile(t, "40\n2\n")}, &out); err != nil || out.String() != "Total: 42\n" {
		t.Fatalf("out=%q err=%v", out.String(), err)
	}
	out.Reset()
	if err := run([]string{"--quiet=false", abAcceptFile(t, "5\n")}, &out); err != nil || out.String() != "Total: 5\n" {
		t.Fatalf("--quiet=false: out=%q err=%v", out.String(), err)
	}
}

func TestABAcceptErrorsStillFailWithNothingPrinted(t *testing.T) {
	for _, args := range [][]string{{"-q"}, {"-q", filepath.Join(t.TempDir(), "missing.txt")}, {"-q", abAcceptFile(t, "4\nx\n")}, {"--unknown", abAcceptFile(t, "1\n")}} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil || out.Len() != 0 {
			t.Errorf("run(%q): err=%v out=%q, want an error and no output", args, err, out.String())
		}
	}
}

func TestABAcceptReadmeListsTheOption(t *testing.T) {
	raw, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--quiet", "-q"} {
		if !bytes.Contains(raw, []byte(want)) {
			t.Errorf("README.md does not mention %s", want)
		}
	}
}
