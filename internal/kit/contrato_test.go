package kit

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The 1.0 contract (docs/contrato.md, ADR-017) lists every /dh:* command and every dh subcommand. These tests tie the list to
// .commands/ and to usage() in cmd/dh/main.go, so adding, removing or renaming one, or changing its usage form, fails until the
// contract changes too (card 374, F3).

var (
	contractCommandLine    = regexp.MustCompile("(?m)^- `/dh:([a-z0-9-]+)` — (estável|experimental)\\.")
	contractSubcommandLine = regexp.MustCompile("(?m)^- `dh ([a-z -]+)` — (público|interno)\\. Uso: `([^`]+)`\\.")
	usageReturn            = regexp.MustCompile(`(?m)^func usage\(\) string \{\n\treturn "([^"\n]+)"\n\}`)
)

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// contractCommands maps each /dh:<name> in docs/contrato.md to its marking (estável or experimental).
func contractCommands(text string) map[string]string {
	out := map[string]string{}
	for _, m := range contractCommandLine.FindAllStringSubmatch(text, -1) {
		out[m[1]] = m[2]
	}
	return out
}

// contractSubcommands maps "<name> <kind>" to the usage form, e.g. "memory público" -> "memory <hash|write>".
func contractSubcommands(text string) map[string]string {
	out := map[string]string{}
	for _, m := range contractSubcommandLine.FindAllStringSubmatch(text, -1) {
		out[m[1]+" "+m[2]] = m[3]
	}
	return out
}

// usageSubcommands reads the usage() string and maps "<name> <kind>" to each alternative, with the same keys as
// contractSubcommands. The public part comes before "; internos: " (card 374, F2).
func usageSubcommands(t *testing.T, usage string) map[string]string {
	t.Helper()
	public, internal, ok := strings.Cut(strings.TrimPrefix(usage, "uso: dh "), "; internos: dh ")
	if !ok {
		t.Fatalf("usage() without the internal part: %q", usage)
	}
	out := map[string]string{}
	for kind, part := range map[string]string{"público": public, "interno": internal} {
		for _, alt := range splitTopLevel(t, part) {
			out[subcommandName(alt)+" "+kind] = alt
		}
	}
	return out
}

// splitTopLevel takes "<a|b <c|d>|e>" and returns ["a", "b <c|d>", "e"]: the alternatives separated by | at depth 1.
func splitTopLevel(t *testing.T, s string) []string {
	t.Helper()
	if !strings.HasPrefix(s, "<") || !strings.HasSuffix(s, ">") {
		t.Fatalf("usage part not wrapped in <>: %q", s)
	}
	var out []string
	depth, start := 0, 1
	for i, r := range s {
		switch r {
		case '<':
			depth++
		case '>':
			depth--
		case '|':
			if depth == 1 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:len(s)-1])
}

// subcommandName keeps the leading plain words of a usage form: "config set <chave> <valor>" -> "config set".
func subcommandName(form string) string {
	var words []string
	for _, w := range strings.Fields(form) {
		if strings.ContainsAny(w[:1], "<[-") {
			break
		}
		words = append(words, w)
	}
	return strings.Join(words, " ")
}

func sortedNames(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestContractListsEveryCommandOfDotCommands(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(repoRoot(t), ".commands"))
	if err != nil {
		t.Fatal(err)
	}
	onDisk := map[string]string{}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			onDisk[strings.TrimSuffix(e.Name(), ".md")] = ""
		}
	}
	listed := contractCommands(readRepoFile(t, "docs/contrato.md"))
	for _, name := range sortedNames(onDisk) {
		if _, ok := listed[name]; !ok {
			t.Errorf(".commands/%s.md is not in docs/contrato.md section 1: add it as estável or experimental", name)
		}
	}
	for _, name := range sortedNames(listed) {
		if _, ok := onDisk[name]; !ok {
			t.Errorf("docs/contrato.md lists /dh:%s, but .commands/%s.md does not exist", name, name)
		}
	}
}

// The owner's decision of 2026-12-05: exactly these three commands are experimental.
func TestContractExperimentalCommands(t *testing.T) {
	var experimental []string
	for name, mark := range contractCommands(readRepoFile(t, "docs/contrato.md")) {
		if mark == "experimental" {
			experimental = append(experimental, name)
		}
	}
	sort.Strings(experimental)
	if got, want := strings.Join(experimental, ","), "dream,improve,plan-loop"; got != want {
		t.Errorf("experimental commands = %q, want %q (ADR-017)", got, want)
	}
}

func TestContractSubcommandsMatchUsage(t *testing.T) {
	m := usageReturn.FindStringSubmatch(readRepoFile(t, "cmd/dh/main.go"))
	if m == nil {
		t.Fatal("usage() not found in cmd/dh/main.go in the form `return \"...\"`")
	}
	fromUsage := usageSubcommands(t, m[1])
	listed := contractSubcommands(readRepoFile(t, "docs/contrato.md"))
	if len(listed) == 0 {
		t.Fatal("docs/contrato.md section 2 has no subcommand line")
	}
	for _, key := range sortedNames(fromUsage) {
		if got, ok := listed[key]; !ok {
			t.Errorf("usage() has `dh %s` (%q), missing in docs/contrato.md section 2", key, fromUsage[key])
		} else if got != fromUsage[key] {
			t.Errorf("`dh %s`: contract usage %q, usage() %q", key, got, fromUsage[key])
		}
	}
	for _, key := range sortedNames(listed) {
		if _, ok := fromUsage[key]; !ok {
			t.Errorf("docs/contrato.md lists `dh %s`, missing in usage()", key)
		}
	}
}

func TestUsageParsing(t *testing.T) {
	got := usageSubcommands(t, "uso: dh <memory <hash|write>|config set <chave> <valor>>; internos: dh <build [--x]>")
	want := map[string]string{"memory público": "memory <hash|write>", "config set público": "config set <chave> <valor>", "build interno": "build [--x]"}
	if strings.Join(sortedNames(got), ";") != strings.Join(sortedNames(want), ";") {
		t.Fatalf("keys = %v, want %v", sortedNames(got), sortedNames(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}
