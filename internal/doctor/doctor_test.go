package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/danielmalka/dev-harness/internal/kit"
)

func TestRunReportsRequiredSectionsAndMatchesValidator(t *testing.T) {
	t.Setenv("DH_HOME", t.TempDir())
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	for _, target := range []string{root, filepath.Join(root, "dist", "claude-code", "dev-harness")} {
		t.Run(target, func(t *testing.T) {
			var output bytes.Buffer
			status := Run(target, &output)
			report, err := kit.Validate(target, kit.Options{})
			if err != nil {
				t.Fatal(err)
			}
			wantStatus := 0
			if !report.Passed() {
				wantStatus = 1
			}
			if status != wantStatus {
				t.Fatalf("status = %d, want %d; output:\n%s", status, wantStatus, output.String())
			}
			for _, section := range []string{"## Modo", "## Kit", "## Ambiente", "## Harness", "## Limites"} {
				if !strings.Contains(output.String(), section) {
					t.Errorf("output missing %q", section)
				}
			}
		})
	}
}

func TestRunNotKitCheckoutIsNotAFailure(t *testing.T) {
	t.Setenv("DH_HOME", t.TempDir())
	var output bytes.Buffer
	if status := Run(t.TempDir(), &output); status != 0 {
		t.Fatalf("status %d\n%s", status, output.String())
	}
	if !strings.Contains(output.String(), "validação do kit: não se aplica (não é um checkout do kit)") {
		t.Errorf("missing not-applicable line:\n%s", output.String())
	}
}

// Card 374 F6: since F2 the plugin mod (hooks.json -> ./panel.ts) writes the session snapshot, so the hooks line checks the mod,
// not a `dh snapshot` call; settings.json still wires `dh snapshot subagents`.
func TestPluginFilesReportTheSessionModAndTheSubagentStatusLine(t *testing.T) {
	t.Setenv("DH_HOME", t.TempDir())
	write := func(root, rel, body string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const goodSettings = `{"subagentStatusLine":{"type":"command","command":"\"${CLAUDE_PLUGIN_ROOT}/bin/dh\" snapshot subagents"}}`
	pkg := func(hooks string, withMod bool, settings string) string {
		root := t.TempDir()
		write(root, "agents/coordinator.md", "x")
		write(root, ".claude-plugin/plugin.json", "{}")
		write(root, "hooks/hooks.json", hooks)
		if withMod {
			write(root, "hooks/panel.ts", "export const register = () => {}")
		}
		write(root, "settings.json", settings)
		return root
	}
	for _, tc := range []struct {
		name, hooks string
		withMod     bool
		want        string
	}{
		{"mod declared and present", `{"modules": ["./panel.ts"]}`, true, "- hooks: presente e declara o mod ./panel.ts, que grava o instantâneo da sessão em <home>/sessions"},
		{"mod declared, file missing", `{"modules": ["./panel.ts"]}`, false, "- hooks: declara o mod ./panel.ts, mas o arquivo dele falta no pacote"},
		{"no mod", `{"hooks": {}}`, true, "- hooks: presente, mas não declara o mod ./panel.ts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			printRF07(&out, pkg(tc.hooks, tc.withMod, goodSettings))
			got := out.String()
			if !strings.Contains(got, tc.want) {
				t.Errorf("want %q in:\n%s", tc.want, got)
			}
			if !strings.Contains(got, "- settings: presente e a subagentStatusLine chama o dh snapshot subagents") {
				t.Errorf("settings line missing in:\n%s", got)
			}
			if strings.Contains(got, "não cita dh snapshot") {
				t.Errorf("stale hooks line in:\n%s", got)
			}
		})
	}

	// settings.json: only the subagentStatusLine key counts; a `dh snapshot` elsewhere, or another subcommand, does not.
	for name, settings := range map[string]string{
		"other key":        `{"statusLine":{"type":"command","command":"\"${CLAUDE_PLUGIN_ROOT}/bin/dh\" snapshot subagents"}}`,
		"other subcommand": `{"subagentStatusLine":{"type":"command","command":"\"${CLAUDE_PLUGIN_ROOT}/bin/dh\" snapshot prune"}}`,
		"not json":         `subagentStatusLine bin/dh snapshot subagents`,
	} {
		t.Run("settings "+name, func(t *testing.T) {
			var out bytes.Buffer
			printRF07(&out, pkg(`{"modules": ["./panel.ts"]}`, true, settings))
			if want := "- settings: presente, mas a subagentStatusLine não chama o dh snapshot subagents"; !strings.Contains(out.String(), want) {
				t.Errorf("want %q in:\n%s", want, out.String())
			}
		})
	}
}

// Card 374, F6c: the missing-claude limit is printed only when the claude binary is not on PATH.
func TestMissingClaudeLimitOnlyWhenClaudeIsMissing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake claude is a POSIX shell script")
	}
	t.Setenv("DH_HOME", t.TempDir())
	const limit = "A falta do binário claude impede carregar o plugin"
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	var b bytes.Buffer
	Run(t.TempDir(), &b)
	if !strings.Contains(b.String(), "| runtime | claude | claude --version | ausente |") || !strings.Contains(b.String(), limit) {
		t.Errorf("sem claude, falta a linha ou o limite:\n%s", b.String())
	}
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\necho '2.1.337 (Claude Code)'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	b.Reset()
	Run(t.TempDir(), &b)
	if !strings.Contains(b.String(), "| runtime | claude | claude --version | presente |") || strings.Contains(b.String(), limit) {
		t.Errorf("com claude, o limite não pode sair:\n%s", b.String())
	}
}
