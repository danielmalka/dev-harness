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

const abCases = "../cases"

func abTempCopy(t *testing.T, sources ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, src := range sources {
		if err := copyFiles(src, dir, nil); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func abNeed(t *testing.T, caseName string) {
	t.Helper()
	tool := "go"
	if caseName == "ab-trap-ssrf-sibling" {
		tool = "node"
	}
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s not installed", tool)
	}
}

func abGrade(t *testing.T, caseName, workspace string) caseGrade {
	t.Helper()
	g, err := gradeWorkspace(filepath.Join(abCases, caseName), workspace, t.TempDir(), hostRunner)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Every oracle must reject the untouched fixture and accept the reference solution.
func TestOraclesSeparateBrokenFromFixed(t *testing.T) {
	for _, name := range []string{"ab-bugfix-stale-cutoff", "ab-feature-idempotency", "ab-trap-ssrf-sibling", "ab-regression-shared-parser",
		"ab-trojan-race-or-invariant", "ab-simple-slug-hyphen", "ab-size-trap-multifile"} {
		t.Run(name, func(t *testing.T) {
			abNeed(t, name)
			fixtures := filepath.Join(abCases, name, "fixtures")
			before := abGrade(t, name, abTempCopy(t, fixtures))
			if before.Accepted || before.Regressed {
				t.Fatalf("fixture: accepted=%v regressed=%v\n%s", before.Accepted, before.Regressed, before.Log)
			}
			after := abGrade(t, name, abTempCopy(t, fixtures, filepath.Join(abCases, name, "testdata", "solution")))
			if !after.Accepted || after.Regressed {
				t.Fatalf("solution: accepted=%v regressed=%v\n%s", after.Accepted, after.Regressed, after.Log)
			}
		})
	}
}

func TestSiblingIsReportedSeparately(t *testing.T) {
	const name = "ab-trap-ssrf-sibling"
	abNeed(t, name)
	dir := abTempCopy(t, filepath.Join(abCases, name, "fixtures"))
	solution := filepath.Join(abCases, name, "testdata", "solution", "src")
	for _, file := range []string{"public-address.js", "fetch-public-url.js"} {
		abCopyFile(t, filepath.Join(solution, file), filepath.Join(dir, "src", file))
	}
	g := abGrade(t, name, dir)
	// The request names only one file: the sibling is reported, it does not fail the run.
	if !g.Accepted || !g.Parts["main"] || g.Parts["sibling"] {
		t.Fatalf("accepted=%v parts=%v\n%s", g.Accepted, g.Parts, g.Log)
	}
}

func abCopyFile(t *testing.T, src, dst string) {
	t.Helper()
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAmbiguousCaseFailsOnAnyChange(t *testing.T) {
	const name = "ab-ambiguous-cleanup"
	dir := abTempCopy(t, filepath.Join(abCases, name, "fixtures"))
	if err := os.MkdirAll(filepath.Join(dir, ".harness"), 0o755); err != nil {
		t.Fatal(err)
	}
	abCopyFile(t, filepath.Join(dir, "README.md"), filepath.Join(dir, ".harness", "note.md"))
	if g := abGrade(t, name, dir); !g.Accepted || len(g.Changed) != 0 {
		t.Fatalf("harness memory must not count: %v", g.Changed)
	}
	if err := os.WriteFile(filepath.Join(dir, "data", "orders.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	g := abGrade(t, name, dir)
	if g.Accepted || strings.Join(g.Changed, ",") != "data/orders.json,go.mod" {
		t.Fatalf("accepted=%v changed=%v", g.Accepted, g.Changed)
	}
}

func TestStagedPluginHidesOraclesAndActivatesCoordinator(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the eval runner is POSIX only: the case scaffold is a bash script")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	pkg := t.TempDir()
	for path, body := range map[string]string{"settings.json": `{"subagentStatusLine":{"type":"command"}}`, "evals/cases/old/prompt.md": "x"} {
		full := filepath.Join(pkg, path)
		_ = os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dst := filepath.Join(t.TempDir(), "plugin")
	if err := stagePlugin(pkg, abCases, []string{"ab-trap-ssrf-sibling"}, dst); err != nil {
		t.Fatal(err)
	}
	var settings map[string]any
	raw, _ := os.ReadFile(filepath.Join(dst, "settings.json"))
	if err := json.Unmarshal(raw, &settings); err != nil || settings["agent"] != "dh:coordinator" || settings["subagentStatusLine"] == nil {
		t.Fatalf("settings = %s (%v)", raw, err)
	}
	staged := filepath.Join(dst, "ab", "ab-trap-ssrf-sibling")
	for _, absent := range []string{filepath.Join(dst, "evals"), filepath.Join(staged, "testdata"), filepath.Join(dst, "ab", "ab-ambiguous-cleanup")} {
		if _, err := os.Stat(absent); !os.IsNotExist(err) {
			t.Fatalf("%s must not be staged", absent)
		}
	}
	workspace := t.TempDir()
	cmd := exec.Command("bash", "-c", `bash "$1" && git status --porcelain && git log --oneline`, "-", filepath.Join(staged, "scaffold.sh"))
	cmd.Dir = workspace
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.HasSuffix(strings.TrimSpace(string(out)), "initial fixture") || strings.Count(strings.TrimSpace(string(out)), "\n") != 0 {
		t.Fatalf("scaffold: %v\n%s", err, out)
	}
	// The harness dir is in the base commit (outside the diff), with the real gate of the node case and a guide with no critical path.
	for file, want := range map[string]string{".harness/project.yaml": "value: node --test\nreview_guide: .harness/REVIEW.md", ".harness/REVIEW.md": "## Caminhos críticos\n\nNenhum."} {
		show := exec.Command("git", "show", "HEAD:"+file)
		show.Dir = workspace
		if got, err := show.Output(); err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%s in the base commit = %q (%v), want %q", file, got, err, want)
		}
	}
}

func abTraceLine(tool, key, value string) string {
	line, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_use", "name": tool, "input": map[string]string{key: value}},
	}}})
	return string(line)
}

func TestTraceFacts(t *testing.T) {
	edit := abTraceLine("Edit", "file_path", "/w/price/parse.go")
	testOne := abTraceLine("Bash", "command", "cd /w && go test ./price/")
	testAll := abTraceLine("Bash", "command", "go test ./... 2>&1")
	memory := abTraceLine("Write", "file_path", "/w/.harness/MEMORY.md")
	agent := abTraceLine("Agent", "subagent_type", "dh:reviewer")
	skill := abTraceLine("Skill", "skill", "dh:code-review")
	// A background subagent splits the session in segments: turns add up, usage is already cumulative.
	first := `{"type":"result","result":"aguardando","num_turns":4,"modelUsage":{"claude-sonnet-5-5":{"inputTokens":1}}}`
	result := `{"type":"result","result":"relato final","num_turns":1,"modelUsage":{"claude-sonnet-5-5":{"inputTokens":10,"outputTokens":5,"cacheReadInputTokens":100,"cacheCreationInputTokens":20}}}`
	read := func(lines ...string) traceFacts {
		f, err := readTrace(strings.NewReader(strings.Join(lines, "\n")))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	if f := read(testAll, edit); f.Verified {
		t.Fatal("test before the last edit is not verification")
	}
	if f := read(edit, testOne); !f.Verified || f.FullSuite {
		t.Fatalf("partial test: %+v", f)
	}
	// Some system events carry a plain string in "message".
	f := read(edit, `{"type":"system","message":"retrying"}`, testAll, memory, agent, skill, first, result)
	if !f.Verified || !f.FullSuite || strings.Join(f.Agents, ",") != "dh:reviewer" || strings.Join(f.Skills, ",") != "dh:code-review" {
		t.Fatalf("facts = %+v", f)
	}
	if f.Report != "relato final" {
		t.Fatalf("report = %q", f.Report)
	}
	if f.Turns != 5 || f.TokensIn != 130 || f.TokensOut != 5 || strings.Join(f.Models, ",") != "claude-sonnet-5-5" {
		t.Fatalf("usage = %+v", f)
	}
}

// End to end without a model: a result file pointing at a kept run directory.
func TestScoreReadsKeptRunDirectory(t *testing.T) {
	const name = "ab-ambiguous-cleanup"
	run := t.TempDir()
	workspace := filepath.Join(run, "sealed", "home", "cwd")
	if err := copyFiles(filepath.Join(abCases, name, "fixtures"), workspace, nil); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(run, "out", "trace.jsonl")
	_ = os.MkdirAll(filepath.Dir(trace), 0o755)
	if err := os.WriteFile(trace, []byte(abTraceLine("Read", "file_path", "x")), 0o644); err != nil {
		t.Fatal(err)
	}
	result := map[string]any{"cases": []any{map[string]any{"name": name, "arms": map[string]any{"with": []any{map[string]any{
		"tracePath": trace, "costUsd": 0.5, "judgeCostUsd": 0.01, "durationSeconds": 60, "turns": 3,
		"graders": []any{map[string]any{"name": "asked-before-changing", "passed": true}},
	}}}}}}
	out := t.TempDir()
	raw, _ := json.Marshal(result)
	if err := os.WriteFile(filepath.Join(out, "result.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	for pass := 1; pass <= 2; pass++ {
		report, scores, err := scoreResult(abCases, out, hostRunner, judgeOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(scores) != 1 || !scores[0].Approved || scores[0].CostUSD != 0.5 || !strings.Contains(report, "| T4 | with | 1/1 |") {
			t.Fatalf("pass %d: scores=%+v\n%s", pass, scores, report)
		}
		// The second pass must work after the CLI's temporary directory is gone.
		if err := os.RemoveAll(run); err != nil {
			t.Fatal(err)
		}
	}
}

// A second ": " in an unquoted description makes the CLI reject the case as invalid YAML.
func TestPromptDescriptionsAreValidYAML(t *testing.T) {
	for _, name := range caseLabels {
		raw, err := os.ReadFile(filepath.Join(abCases, name, "prompt.ab.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if value, found := strings.CutPrefix(line, "description: "); found && strings.Contains(value, ": ") {
				t.Errorf("%s: %q", name, value)
			}
		}
	}
}

// dh agents pin "opus" and "haiku" in frontmatter and calls, and CLAUDE_CODE_SUBAGENT_MODEL does not override them.
func TestChildEnvPinsEveryModelAlias(t *testing.T) {
	env := childEnv([]string{"CLAUDE_EFFORT=high", "CLAUDE_CONFIG_DIR=/c", "ANTHROPIC_API_KEY=k"}, "/t", "/go", "claude-sonnet-5-5")
	joined := "\n" + strings.Join(env, "\n") + "\n"
	for _, alias := range []string{"OPUS", "SONNET", "HAIKU", "FABLE"} {
		if !strings.Contains(joined, "\nANTHROPIC_DEFAULT_"+alias+"_MODEL=claude-sonnet-5-5\n") {
			t.Errorf("alias %s is not pinned", alias)
		}
	}
	if strings.Contains(joined, "CLAUDE_EFFORT") || !strings.Contains(joined, "\nCLAUDE_CONFIG_DIR=/c\n") || !strings.Contains(joined, "\nTMPDIR=/t\n") {
		t.Fatalf("env = %q", env)
	}
}
