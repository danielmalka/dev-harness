package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const missingBinaryMessage = "dh: sem o programa dh para "

// copyWrapper puts the real bin/dh of the plugin source in an empty temp folder (no platform binary next to it).
func copyWrapper(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "adapters", "claude-code", "plugin", "bin", "dh"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "dh"), data, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Card 374, F2: a missing binary exits 1 with a pt-BR message (ADR-011); a present one gets the arguments and its exit code.
func TestWrapperMissingBinaryExitsOneInPortuguese(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("bin/dh is the POSIX wrapper")
	}
	dir := copyWrapper(t)
	cmd := exec.Command("sh", filepath.Join(dir, "dh"), "doctor")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || !strings.HasPrefix(stderr.String(), missingBinaryMessage) {
		t.Fatalf("missing binary: err=%v stderr=%q", err, stderr.String())
	}

	platform := runtime.GOOS + "_" + runtime.GOARCH
	fake := filepath.Join(dir, platform, "dh")
	if err := os.MkdirAll(filepath.Dir(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"args:$*\"\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("sh", filepath.Join(dir, "dh"), "harness-path", "--json").Output()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 || string(out) != "args:harness-path --json\n" {
		t.Fatalf("present binary: err=%v out=%q", err, out)
	}
}

// bin/dh.cmd cannot run here; its missing-binary branch must say the same text and exit 1.
func TestWrapperCmdMissingBinaryExitsOne(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "adapters", "claude-code", "plugin", "bin", "dh.cmd"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "echo "+missingBinaryMessage+"windows_amd64;") || !strings.Contains(text, "exit /b 1") || strings.Contains(text, "exit /b 0") {
		t.Fatalf("dh.cmd missing-binary branch:\n%s", text)
	}
}
