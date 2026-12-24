package build

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

const skillSizeLimit = 24000 // agy loads only the first 24000 bytes of a SKILL.md

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// buildRepoAntigravity builds the real sources into a temp dir and returns the agy package path.
func buildRepoAntigravity(t *testing.T) (root, claude, agy string) {
	t.Helper()
	root = repoRoot(t)
	claude = filepath.Join(t.TempDir(), "dev-harness")
	if err := Build(root, Options{Output: claude, NoBinaries: true}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	return root, claude, claude + "-antigravity"
}

func agentFrontmatter(t *testing.T, path string) (model string, tools []string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fm := strings.SplitN(string(data), "\n---\n", 2)[0]
	if m := regexp.MustCompile(`(?m)^model:\s*(\S+)\s*$`).FindStringSubmatch(fm); m != nil {
		model = m[1]
	}
	inTools := false
	for _, line := range strings.Split(fm, "\n") {
		switch {
		case line == "tools:":
			inTools = true
		case inTools && strings.HasPrefix(line, "  - "):
			tools = append(tools, strings.TrimPrefix(line, "  - "))
		default:
			inTools = false
		}
	}
	return model, tools
}

func TestAntigravityPackage(t *testing.T) {
	root, _, agy := buildRepoAntigravity(t)

	t.Run("layout without hooks, mod, binary or claude manifest (R2, R9, R10)", func(t *testing.T) {
		if _, err := os.Stat(filepath.Join(agy, "plugin.json")); err != nil {
			t.Fatal(err)
		}
		for _, absent := range []string{"hooks", "hooks.json", ".claude-plugin", "bin", "settings.json", "commands", "evals"} {
			if _, err := os.Stat(filepath.Join(agy, absent)); err == nil {
				t.Errorf("package must not contain %s", absent)
			}
		}
		var manifest struct {
			Runtime  struct{ Primary string }
			Binaries []any
		}
		data, err := os.ReadFile(filepath.Join(agy, "harness-manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &manifest); err != nil {
			t.Fatal(err)
		}
		if manifest.Runtime.Primary != "antigravity" || len(manifest.Binaries) != 0 {
			t.Errorf("unexpected manifest: %+v", manifest)
		}
	})

	t.Run("models (R5)", func(t *testing.T) {
		paths, _ := filepath.Glob(filepath.Join(agy, "agents", "*.md"))
		if len(paths) != 13 {
			t.Fatalf("agents: got %d, want 13", len(paths))
		}
		for _, path := range paths {
			name := strings.TrimSuffix(filepath.Base(path), ".md")
			model, _ := agentFrontmatter(t, path)
			want := "inherit"
			if name == "repo-scout" || name == "docs-guide" {
				want = "flash"
			}
			if model != want {
				t.Errorf("%s: model %q, want %q", name, model, want)
			}
		}
	})

	t.Run("tools and dispatch lock (R6)", func(t *testing.T) {
		paths, _ := filepath.Glob(filepath.Join(agy, "agents", "*.md"))
		for _, path := range paths {
			name := strings.TrimSuffix(filepath.Base(path), ".md")
			_, tools := agentFrontmatter(t, path)
			has := false
			for _, tool := range tools {
				has = has || tool == "invoke_subagent"
			}
			if has != (name == "coordinator") {
				t.Errorf("%s: invoke_subagent=%v, tools=%v", name, has, tools)
			}
			switch name {
			case "repo-scout", "reviewer", "document-validator":
				want := "read_file,send_message"
				if got := strings.Join(tools, ","); got != want {
					t.Errorf("%s: tools %q, want %q", name, got, want)
				}
			case "tester":
				// Read maps to read_file; Write and mcp__* have no agy equivalent (PRD-042).
				if got := strings.Join(tools, ","); got != "read_file" {
					t.Errorf("%s: tools %q, want read_file", name, got)
				}
			case "coordinator":
			default:
				if len(tools) != 0 {
					t.Errorf("%s: unexpected tools %v", name, tools)
				}
			}
		}
	})

	t.Run("agent descriptions are one sentence without examples", func(t *testing.T) {
		paths, _ := filepath.Glob(filepath.Join(agy, "agents", "*.md"))
		total := 0
		for _, path := range paths {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "<example>") || strings.Contains(string(data), "Exemplos:") {
				t.Errorf("%s keeps the examples block", path)
			}
			m := regexp.MustCompile(`(?m)^description: (".*")$`).FindStringSubmatch(string(data))
			if m == nil {
				t.Fatalf("%s: description is not a single quoted line", path)
			}
			var description string
			if err := json.Unmarshal([]byte(m[1]), &description); err != nil {
				t.Fatal(err)
			}
			total += len([]rune(description))
		}
		if total > 2500 {
			t.Errorf("descriptions sum to %d characters, limit 2500", total)
		}
	})

	t.Run("every command becomes a dh- prefixed skill (R7)", func(t *testing.T) {
		commands, _ := filepath.Glob(filepath.Join(root, ".commands", "*.md"))
		if len(commands) == 0 {
			t.Fatal("no commands in sources")
		}
		for _, command := range commands {
			name := strings.TrimSuffix(filepath.Base(command), ".md")
			got, err := os.ReadFile(filepath.Join(agy, "skills", "dh-"+name, "SKILL.md"))
			if err != nil || !strings.HasPrefix(string(got), "---\nname: dh-"+name+"\n") {
				t.Errorf("command %s is not the skill dh-%s: %v", name, name, err)
			}
			if _, err := os.Stat(filepath.Join(agy, "skills", name)); err == nil {
				t.Errorf("package keeps the raw skills/%s", name)
			}
		}
	})

	t.Run("/dh:<command> becomes /dh-<command> in the whole package", func(t *testing.T) {
		commands, _ := filepath.Glob(filepath.Join(root, ".commands", "*.md"))
		known := map[string]bool{}
		for _, command := range commands {
			known[strings.TrimSuffix(filepath.Base(command), ".md")] = true
		}
		sawDash := false
		_ = filepath.WalkDir(agy, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, _ := os.ReadFile(path)
			for _, m := range commandRef.FindAllSubmatch(data, -1) {
				if known[string(m[1])] {
					t.Errorf("%s keeps %s", path, m[0])
				}
			}
			sawDash = sawDash || regexp.MustCompile(`/dh-[a-z]`).Match(data)
			return nil
		})
		if !sawDash {
			t.Error("no /dh-<command> reference in the package")
		}
		data, err := os.ReadFile(filepath.Join(agy, "skills", "dh-consolidate-memory", "SKILL.md"))
		if err != nil || !bytes.Contains(data, []byte("/dh-consolidate-memory")) || bytes.Contains(data, []byte("/dh:consolidate")) {
			t.Errorf("consolidate-memory must cite /dh-consolidate-memory and no /dh:consolidate: %v", err)
		}
	})

	t.Run("the Claude Code package keeps /dh:", func(t *testing.T) {
		_, claude, _ := buildRepoAntigravity(t)
		data, err := os.ReadFile(filepath.Join(claude, "commands", "plan.md"))
		if err != nil || !bytes.Contains(data, []byte("/dh:")) || bytes.Contains(data, []byte("/dh-")) {
			t.Errorf("claude package command plan must keep /dh: only: %v", err)
		}
	})

	t.Run("SKILL.md size limit (R8)", func(t *testing.T) {
		for _, base := range []string{filepath.Join(root, ".skills"), filepath.Join(agy, "skills")} {
			paths, _ := filepath.Glob(filepath.Join(base, "*", "SKILL.md"))
			for _, path := range paths {
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if info.Size() > skillSizeLimit {
					t.Errorf("%s: %d bytes, limit %d", path, info.Size(), skillSizeLimit)
				}
			}
		}
	})
}

func TestAntigravityBuildIsIdempotent(t *testing.T) {
	root := repoRoot(t)
	claude := filepath.Join(t.TempDir(), "dev-harness")
	snapshot := func() map[string]string {
		files := map[string]string{}
		agy := claude + "-antigravity"
		_ = filepath.WalkDir(agy, func(path string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				data, _ := os.ReadFile(path)
				rel, _ := filepath.Rel(agy, path)
				files[rel] = string(data)
			}
			return nil
		})
		return files
	}
	var runs []map[string]string
	for i := 0; i < 2; i++ {
		if err := Build(root, Options{Output: claude, NoBinaries: true}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		runs = append(runs, snapshot())
	}
	var diff []string
	for name, content := range runs[0] {
		if runs[1][name] != content {
			diff = append(diff, name)
		}
	}
	sort.Strings(diff)
	if len(runs[0]) != len(runs[1]) || len(diff) > 0 {
		t.Fatalf("second build changed the package: %v", diff)
	}
}

func TestAntigravityCustomOutputLeavesRealDistAlone(t *testing.T) {
	root := repoRoot(t)
	real := filepath.Join(root, "dist", "antigravity", "dev-harness", "harness-manifest.json")
	before, beforeErr := os.ReadFile(real)
	output := filepath.Join(t.TempDir(), "dev-harness")
	if err := Build(root, Options{Output: output, NoBinaries: true}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	after, afterErr := os.ReadFile(real)
	if (beforeErr == nil) != (afterErr == nil) || !bytes.Equal(before, after) {
		t.Fatal("a build with a custom Output touched the real dist/antigravity")
	}
}

func TestAntigravityOutputOverlapIsRejected(t *testing.T) {
	root := repoRoot(t)
	base := t.TempDir()
	output := filepath.Join(base, "dev-harness")
	for name, agy := range map[string]string{
		"same":   output,
		"inside": filepath.Join(output, "agy"),
		"parent": base,
	} {
		if err := os.MkdirAll(output, 0o755); err != nil {
			t.Fatal(err)
		}
		sentinel := filepath.Join(output, "sentinel")
		if err := os.WriteFile(sentinel, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Build(root, Options{Output: output, AntigravityOutput: agy, NoBinaries: true}, &bytes.Buffer{}); err == nil {
			t.Errorf("%s: Build accepted overlapping outputs", name)
		}
		if _, err := os.Stat(sentinel); err != nil {
			t.Errorf("%s: the Claude Code output was deleted", name)
		}
	}
}

func TestAntigravityOutputFailureKeepsPreviousClaudePackage(t *testing.T) {
	root := repoRoot(t)
	base := t.TempDir()
	output := filepath.Join(base, "dev-harness")
	if err := os.MkdirAll(output, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(output, "sentinel")
	if err := os.WriteFile(sentinel, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(base, "blocker") // a file, so the agy output's parent cannot be created
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	err := Build(root, Options{Output: output, AntigravityOutput: filepath.Join(blocker, "agy"), NoBinaries: true}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("Build succeeded with an unwritable agy output")
	}
	if data, readErr := os.ReadFile(sentinel); readErr != nil || string(data) != "previous" {
		t.Fatalf("the previous Claude Code package changed: %v", readErr)
	}
}

func TestBuildKeepsPreexistingBackupNamedFile(t *testing.T) {
	root := repoRoot(t)
	output := filepath.Join(t.TempDir(), "dev-harness")
	for _, dir := range []string{output, output + "-antigravity"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	keep := output + ".dh-old"
	if err := os.WriteFile(keep, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Build(root, Options{Output: output, NoBinaries: true}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(keep); err != nil || string(data) != "mine" {
		t.Fatalf("a preexisting %s was removed: %v", keep, err)
	}
}

func TestRewriteCommandRefsLeavesUnknownForms(t *testing.T) {
	known := map[string]bool{"plan": true, "plan-slice": true}
	got := string(rewriteCommandRefs([]byte("/dh:plan /dh:plan-slice /dh: /dh:unknown /dh:plan."), known))
	want := "/dh-plan /dh-plan-slice /dh: /dh:unknown /dh-plan."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAntigravityCommandCollidingWithDhSkillFails(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{
		"templates/t.md":        "t\n",
		"profiles/p.yaml":       "p: 1\n",
		".skills/dh-x/SKILL.md": "---\nname: dh-x\n---\n",
		".commands/x.md":        "---\nname: x\n---\n",
	} {
		if err := writeFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	err := buildAntigravity(root, filepath.Join(t.TempDir(), "pkg"), "0.0.0", Options{})
	if err == nil || !strings.Contains(err.Error(), "colide") {
		t.Fatalf("want collision error, got %v", err)
	}
}
