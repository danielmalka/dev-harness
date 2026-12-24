package kit

import (
	"fmt"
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
	contractSubcommandLine = regexp.MustCompile("(?m)^- `dh ([a-z -]+)` — (público|interno|experimental)\\. Uso: `([^`]+)`\\.")
	usageReturn            = regexp.MustCompile(`(?m)^func usage\(\) string \{\n\treturn "([^"\n]+)"\n\}`)
	memUsageConst          = regexp.MustCompile(`(?m)^\tconst memUsage = "([^"\n]+)"$`)
	contractMemUsageLine   = regexp.MustCompile("(?m)^- Uso completo do `dh memory`: `([^`]+)`\\.")
	triagemUsageConst      = regexp.MustCompile(`(?m)^const triagemUsage = "([^"\n]+)"$`)
	decidirUsageConst      = regexp.MustCompile(`(?m)^const decidirUsage = "([^"\n]+)"$`)
	contractDecidirLine    = regexp.MustCompile("(?m)^- Uso completo do `dh decidir`: `([^`]+)`\\.")
	contractTriagemLine    = regexp.MustCompile("(?m)^- Uso completo do `dh triagem`: `([^`]+)`\\.")
	pcUsageConst           = regexp.MustCompile(`(?m)^const pcUsage = "([^"\n]+)"$`)
	contractPcUsageLine    = regexp.MustCompile("(?m)^- Uso completo do `dh pacote-cego`: `([^`]+)`\\.")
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

// parseUsage reads the usage() string and maps "<name> <kind>" to each alternative, with the same keys as
// contractSubcommands. The public part comes before "; internos: " (card 374, F2). Two alternatives with the same name
// and kind are an error, so one cannot hide the other.
func parseUsage(usage string) (map[string]string, error) {
	public, internal, ok := strings.Cut(strings.TrimPrefix(usage, "uso: dh "), "; internos: dh ")
	if !ok {
		return nil, fmt.Errorf("usage() without the internal part: %q", usage)
	}
	internal, experimental, _ := strings.Cut(internal, "; experimentais: dh ") // PRD-037 C: the experimental part is optional
	out := map[string]string{}
	for _, part := range []struct{ kind, text string }{{"público", public}, {"interno", internal}, {"experimental", experimental}} {
		if part.text == "" {
			continue
		}
		alts, err := splitTopLevel(part.text)
		if err != nil {
			return nil, err
		}
		for _, alt := range alts {
			key := subcommandName(alt) + " " + part.kind
			if prev, dup := out[key]; dup {
				return nil, fmt.Errorf("usage() lists `dh %s` twice: %q and %q", key, prev, alt)
			}
			out[key] = alt
		}
	}
	return out, nil
}

// splitTopLevel takes "<a|b <c|d>|e>" and returns ["a", "b <c|d>", "e"]: the alternatives separated by | at depth 1.
func splitTopLevel(s string) ([]string, error) {
	if !strings.HasPrefix(s, "<") || !strings.HasSuffix(s, ">") {
		return nil, fmt.Errorf("usage part not wrapped in <>: %q", s)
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
	return append(out, s[start:len(s)-1]), nil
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

// The owner's decision of 2026-12-05: exactly these three commands were experimental;
// KIT-E5 removed them, so no command is experimental.
func TestContractExperimentalCommands(t *testing.T) {
	var experimental []string
	for name, mark := range contractCommands(readRepoFile(t, "docs/contrato.md")) {
		if mark == "experimental" {
			experimental = append(experimental, name)
		}
	}
	sort.Strings(experimental)
	if got, want := strings.Join(experimental, ","), ""; got != want {
		t.Errorf("experimental commands = %q, want %q (ADR-017)", got, want)
	}
}

func TestContractSubcommandsMatchUsage(t *testing.T) {
	m := usageReturn.FindStringSubmatch(readRepoFile(t, "cmd/dh/main.go"))
	if m == nil {
		t.Fatal("usage() not found in cmd/dh/main.go in the form `return \"...\"`")
	}
	fromUsage, err := parseUsage(m[1])
	if err != nil {
		t.Fatal(err)
	}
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

// dh memory hides its flags (--file, --expect, --from) in memUsage, not in usage(); the contract quotes it whole.
func TestContractMemoryFullUsage(t *testing.T) {
	m := memUsageConst.FindStringSubmatch(readRepoFile(t, "cmd/dh/main.go"))
	if m == nil {
		t.Fatal("const memUsage not found in cmd/dh/main.go")
	}
	c := contractMemUsageLine.FindStringSubmatch(readRepoFile(t, "docs/contrato.md"))
	if c == nil {
		t.Fatal("docs/contrato.md section 2 has no line `- Uso completo do `dh memory`: ...`")
	}
	if c[1] != m[1] {
		t.Errorf("dh memory: contract %q, memUsage %q", c[1], m[1])
	}
}

// dh pacote-cego hides its verbs and flags in pcUsage too (card 440).
func TestContractPacoteCegoFullUsage(t *testing.T) {
	m := pcUsageConst.FindStringSubmatch(readRepoFile(t, "cmd/dh/pacote_cego.go"))
	if m == nil {
		t.Fatal("const pcUsage not found in cmd/dh/pacote_cego.go")
	}
	c := contractPcUsageLine.FindStringSubmatch(readRepoFile(t, "docs/contrato.md"))
	if c == nil {
		t.Fatal("docs/contrato.md section 2 has no line `- Uso completo do `dh pacote-cego`: ...`")
	}
	if c[1] != m[1] {
		t.Errorf("dh pacote-cego: contract %q, pcUsage %q", c[1], m[1])
	}
}

// PRD-037 C, PRD-038 A: triagem and decidir are the only experimental subcommands (ADR-017); each quotes its whole usage from its const in the contract.
func TestContractExperimentalSubcommand(t *testing.T) {
	var experimental []string
	for key := range contractSubcommands(readRepoFile(t, "docs/contrato.md")) {
		if name, ok := strings.CutSuffix(key, " experimental"); ok {
			experimental = append(experimental, name)
		}
	}
	sort.Strings(experimental)
	if got := strings.Join(experimental, ","); got != "decidir,triagem" {
		t.Errorf("experimental subcommands = %q, want decidir,triagem", got)
	}
	m := triagemUsageConst.FindStringSubmatch(readRepoFile(t, "cmd/dh/triagem.go"))
	if m == nil {
		t.Fatal("const triagemUsage not found in cmd/dh/triagem.go")
	}
	c := contractTriagemLine.FindStringSubmatch(readRepoFile(t, "docs/contrato.md"))
	if c == nil {
		t.Fatal("docs/contrato.md section 2 has no line `- Uso completo do `dh triagem`: ...`")
	}
	if c[1] != m[1] {
		t.Errorf("dh triagem: contract %q, triagemUsage %q", c[1], m[1])
	}
	d := decidirUsageConst.FindStringSubmatch(readRepoFile(t, "cmd/dh/decidir.go"))
	if d == nil {
		t.Fatal("const decidirUsage not found in cmd/dh/decidir.go")
	}
	cd := contractDecidirLine.FindStringSubmatch(readRepoFile(t, "docs/contrato.md"))
	if cd == nil {
		t.Fatal("docs/contrato.md section 2 has no line `- Uso completo do dh decidir`")
	}
	if cd[1] != d[1] {
		t.Errorf("dh decidir: contract %q, decidirUsage %q", cd[1], d[1])
	}
}

// PRD-040: the contract names the global folder field and the three always-global top-level names.
func TestContractNamesGlobalData(t *testing.T) {
	c := readRepoFile(t, "docs/contrato.md")
	for _, want := range []string{`"global"`, "`pdocs/`", "`mocks/`", "`local.yaml`"} {
		if !strings.Contains(c, want) {
			t.Errorf("docs/contrato.md does not mention %s", want)
		}
	}
}

func TestUsageParsing(t *testing.T) {
	got, err := parseUsage("uso: dh <memory <hash|write>|config set <chave> <valor>>; internos: dh <build [--x]>; experimentais: dh <triagem <antes|fim>>")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"memory público": "memory <hash|write>", "config set público": "config set <chave> <valor>", "build interno": "build [--x]", "triagem experimental": "triagem <antes|fim>"}
	if strings.Join(sortedNames(got), ";") != strings.Join(sortedNames(want), ";") {
		t.Fatalf("keys = %v, want %v", sortedNames(got), sortedNames(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	for _, bad := range []string{
		"uso: dh <link [--json]|link [nome]>; internos: dh <build>", // same name twice: one would hide the other
		"uso: dh <doctor>",                     // no internal part
		"uso: dh doctor; internos: dh <build>", // public part not wrapped in <>
	} {
		if _, err := parseUsage(bad); err == nil {
			t.Errorf("parseUsage(%q): want error", bad)
		}
	}
}
