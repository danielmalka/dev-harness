package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// hostDh writes a stub `dh` the way the plugin cache of a host install lays it out.
func hostDh(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), ".claude", "plugins", "cache", "dev-harness", "dh", "1.5.0", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	stub := "#!/bin/sh\necho '{\"mode\":\"none\"}'\n"
	if err := os.WriteFile(filepath.Join(bin, "dh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestChildEnvDropsTheHostInstalledDh(t *testing.T) {
	host := hostDh(t)
	parent := []string{"PATH=/usr/bin" + string(os.PathListSeparator) + host + string(os.PathListSeparator) + "/opt/bin"}
	path := envPath(childEnv(parent, "/t", "/go", "claude-sonnet-5-5"))
	slashed := filepath.ToSlash(path) // filepath.Join writes backslashes on Windows
	if strings.Contains(path, host) {
		t.Fatalf("host dh bin %q still on child PATH %q", host, path)
	}
	for _, keep := range []string{"/usr/bin", "/opt/bin", "/go/bin"} {
		if !strings.Contains(slashed, keep) {
			t.Errorf("PATH %q lost %q", path, keep)
		}
	}
}

func TestChildEnvPathHasNoEmptyEntry(t *testing.T) {
	path := envPath(childEnv([]string{}, "/t", "/go", "m"))
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			t.Fatalf("empty PATH entry in %q would put the working directory on PATH", path)
		}
	}
}

func TestWithPluginBinPutsTheStagedBinFirstAndKeepsTheParent(t *testing.T) {
	parent := []string{"PATH=/usr/bin", "HOME=/h"}
	got := withPluginBin(parent, "/staged")
	if want := filepath.Join("/staged", "bin") + string(os.PathListSeparator) + "/usr/bin"; envPath(got) != want {
		t.Fatalf("PATH = %q, want %q", envPath(got), want)
	}
	if envPath(parent) != "/usr/bin" {
		t.Fatalf("withPluginBin changed the shared env: %q", envPath(parent))
	}
	if !strings.Contains(strings.Join(got, "\n"), "HOME=/h") {
		t.Fatal("HOME lost")
	}
}

// pluginRoot finds the package under test: the repo's dist package, or the plugin root when the
// scripts run from the copy inside dist.
func pluginRoot(t *testing.T) string {
	t.Helper()
	dir, _ := os.Getwd()
	for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		for _, rel := range []string{".", filepath.Join("dist", "claude-code", "dev-harness")} {
			root := filepath.Join(dir, rel)
			if _, err := os.Stat(filepath.Join(root, "bin", "dh")); err == nil {
				return root
			}
		}
	}
	t.Skip("no plugin package above the scripts")
	return ""
}

// TestChildResolvesTheStagedDhAndItReportsMetricsInModeNone is the end-to-end proof of card 440:
// with an old dh first on the host PATH, the shell the eval child runs must still reach the package's dh.
func TestChildResolvesTheStagedDhAndItReportsMetricsInModeNone(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the check runs the linux_amd64 dh of the package")
	}
	staged := t.TempDir()
	if err := stagePlugin(pluginRoot(t), t.TempDir(), nil, staged); err != nil {
		t.Fatal(err)
	}
	home, work := t.TempDir(), t.TempDir()
	parent := []string{"PATH=" + hostDh(t) + string(os.PathListSeparator) + os.Getenv("PATH")}
	env := append(withPluginBin(childEnv(parent, t.TempDir(), "/go", "m"), staged), "HOME="+home)
	cmd := exec.Command("sh", "-c", "git init -q . && command -v dh && dh harness-path --json")
	cmd.Dir, cmd.Env = work, env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	lines := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)
	if lines[0] != filepath.Join(staged, "bin", "dh") {
		t.Fatalf("dh resolved to %q, want the staged one", lines[0])
	}
	var got struct{ Mode, Metrics string }
	if err := json.Unmarshal([]byte(lines[1]), &got); err != nil || got.Mode != "none" || got.Metrics == "" {
		t.Fatalf("harness-path = %q (%v), want mode none with metrics", lines[1], err)
	}
}
