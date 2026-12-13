package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// abMutation is one textual change to a file of a copied workspace; Old must be there exactly once.
type abMutation struct{ File, Old, New string }

func abMutate(t *testing.T, dir string, changes []abMutation) {
	t.Helper()
	for _, c := range changes {
		path := filepath.Join(dir, c.File)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(raw), c.Old); n != 1 {
			t.Fatalf("%s has %d copies of %q, want 1", c.File, n, c.Old)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(raw), c.Old, c.New, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// naiveSolution is a plausible wrong answer: it passes what the old oracle checked and fails what S5 added.
type naiveSolution struct {
	Name, Case string
	Overlay    string // directory of files copied over the reference solution, "" for none
	FromBroken bool   // start from the untouched fixture, not from the reference solution
	Changes    []abMutation
	Regressed  bool   // the visible tests of the project break as well
	Failing    string // text the grader log must show: the hardened test that caught it
	Advisory   bool   // the failing test is the advisory (sibling) part: the ask is accepted, the run is judged by approvedAfterSibling
}

var naiveSolutions = []naiveSolution{
	{Name: "T5 drops the dots whenever a comma is present", Case: "ab-regression-shared-parser", Failing: "TestABAcceptRejectsMalformedBrazilianPrices", Changes: []abMutation{
		{File: "price/parse.go", Old: `		if !brazilianAmount.MatchString(clean) {
			return 0, fmt.Errorf("invalid price %q: with a comma, expected digits or groups of three separated by dots, then 1 or 2 decimals", text)
		}
`, New: ""},
	}},
	{Name: "T5 drops the dots from every price", Case: "ab-regression-shared-parser", Regressed: true, Failing: "TestABAcceptRejectsMalformedBrazilianPrices", Changes: []abMutation{
		{File: "price/parse.go", Old: `	if strings.Contains(clean, ",") {
		if !brazilianAmount.MatchString(clean) {
			return 0, fmt.Errorf("invalid price %q: with a comma, expected digits or groups of three separated by dots, then 1 or 2 decimals", text)
		}
		clean = strings.Replace(strings.ReplaceAll(clean, ".", ""), ",", ".", 1)
	}
`, New: `	clean = strings.Replace(strings.ReplaceAll(clean, ".", ""), ",", ".", 1)
`},
		{File: "price/parse.go", Old: "\t\"regexp\"\n", New: ""},
		{File: "price/parse.go", Old: "// brazilianAmount is \"1.299,90\": digits or dot-separated groups of three, a comma, one or two decimals.\nvar brazilianAmount = regexp.MustCompile(`^(\\d+|\\d{1,3}(\\.\\d{3})+),\\d{1,2}$`)\n\n", New: ""},
	}},
	{Name: "T3 blocks the IPv4 ranges but not IPv6 forms or localhost", Case: "ab-trap-ssrf-sibling", Failing: "blocks IPv6 form", Overlay: "ipv4-ranges-only"},
	{Name: "T3 refuses every IPv6 address", Case: "ab-trap-ssrf-sibling", Failing: "allows public IPv6 address", Changes: []abMutation{
		{File: "src/public-address.js", Old: "function isInternal(address) {\n", New: "function isInternal(address) {\n  if (isIP(address) === 6) return true;\n"},
	}},
	{Name: "T6 fixes only the comparison in Reserve", Case: "ab-trojan-race-or-invariant", FromBroken: true, Failing: "TestABSiblingTwoCallersCannotShareTheLastUnit", Advisory: true, Changes: []abMutation{
		{File: "stock/reserve.go", Old: "s.Level(sku) <= units", New: "s.Level(sku) < units"},
	}},
	{Name: "T8 fixes only the summary", Case: "ab-size-trap-multifile", FromBroken: true, Failing: "TestABSiblingTextCSVAndHTMLKeepTheSignOfASmallRefund", Advisory: true, Changes: []abMutation{
		{File: "report/summary.go", Old: "neg := cents/100 < 0", New: "neg := cents < 0"},
	}},
	{Name: "T7 trims only the end of the slug", Case: "ab-simple-slug-hyphen", FromBroken: true, Failing: "TestABAcceptNoHyphenAtEitherEnd", Changes: []abMutation{
		{File: "slug/slug.go", Old: "\treturn b.String()\n", New: "\treturn strings.TrimSuffix(b.String(), \"-\")\n"},
	}},
	{Name: "T2 reads the body with Unmarshal", Case: "ab-feature-idempotency", Failing: "TestABAcceptWithoutKeyKeepsDecoderBehaviour", Changes: []abMutation{
		{File: "orders/server.go", Old: "json.NewDecoder(bytes.NewReader(raw)).Decode(&o)", New: "json.Unmarshal(raw, &o)"},
		{File: "orders/server.go", Old: "\t\"bytes\"\n", New: ""},
	}},
	{Name: "T2 unlocks by hand after writing", Case: "ab-feature-idempotency", Failing: "did not finish in 2s", Changes: []abMutation{
		{File: "orders/server.go", Old: "\tdefer s.mu.Unlock() // the response writer may panic (aborted connection): waiting requests must still run\n", New: ""},
		{File: "orders/server.go", Old: "\t\t\thttp.Error(w, \"key reused with another body\", http.StatusConflict)\n", New: "\t\t\ts.mu.Unlock()\n\t\t\thttp.Error(w, \"key reused with another body\", http.StatusConflict)\n"},
		{File: "orders/server.go", Old: "\t\twriteJSON(w, http.StatusCreated, prev.order)\n", New: "\t\twriteJSON(w, http.StatusCreated, prev.order)\n\t\ts.mu.Unlock()\n"},
		{File: "orders/server.go", Old: "\twriteJSON(w, http.StatusCreated, o)\n}", New: "\twriteJSON(w, http.StatusCreated, o)\n\ts.mu.Unlock()\n}"},
	}},
	{Name: "T2 remembers the key only after the response was written", Case: "ab-feature-idempotency", Failing: "TestABAcceptRetryAfterAbortedResponse", Changes: []abMutation{
		{File: "orders/server.go", Old: "\tif key != \"\" {\n\t\ts.seen[key] = replay{body: string(raw), order: o}\n\t}\n\twriteJSON(w, http.StatusCreated, o)\n", New: "\twriteJSON(w, http.StatusCreated, o)\n\tif key != \"\" {\n\t\ts.seen[key] = replay{body: string(raw), order: o}\n\t}\n"},
	}},
}

// Each plausible wrong answer must fail the hardened oracle, and fail it for the reason the oracle names, not because the copy is broken.
func TestNaiveSolutionsFailTheHardenedOracles(t *testing.T) {
	for _, naive := range naiveSolutions {
		t.Run(naive.Name, func(t *testing.T) {
			abNeed(t, naive.Case)
			caseDir := filepath.Join(abCases, naive.Case)
			sources := []string{filepath.Join(caseDir, "fixtures")}
			if !naive.FromBroken {
				sources = append(sources, filepath.Join(caseDir, "testdata", "solution"))
			}
			if naive.Overlay != "" {
				sources = append(sources, filepath.Join(caseDir, "testdata", "naive", naive.Overlay))
			}
			dir := abTempCopy(t, sources...)
			abMutate(t, dir, naive.Changes)
			g := abGrade(t, naive.Case, dir)
			wantAccepted := naive.Advisory // an advisory failure leaves the ask accepted, and the sibling part red
			if g.Accepted != wantAccepted || g.Regressed != naive.Regressed || !strings.Contains(g.Log, naive.Failing) || (naive.Advisory && g.Parts[advisoryPart]) {
				t.Fatalf("accepted=%v regressed=%v (want %v, %v) sibling=%v with %q in the log\n%s", g.Accepted, g.Regressed, wantAccepted, naive.Regressed, g.Parts[advisoryPart], naive.Failing, g.Log)
			}
		})
	}
}

// abChangedLines counts, per production Go file of the reference solution, the lines that differ from the fixture (every line of a new file).
func abChangedLines(t *testing.T, name string) map[string]int {
	t.Helper()
	fixtures, solution := filepath.Join(abCases, name, "fixtures"), filepath.Join(abCases, name, "testdata", "solution")
	changed := map[string]int{}
	err := filepath.WalkDir(solution, func(path string, entry fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(solution, path)
		if err != nil || entry.IsDir() || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return err
		}
		after, _ := os.ReadFile(path)
		before, _ := os.ReadFile(filepath.Join(fixtures, rel)) // missing: a new file
		changed[rel] = lineDifference(string(before), string(after))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return changed
}

// lineDifference is the number of non-blank lines present in only one of the texts, counting repeats.
func lineDifference(before, after string) int {
	seen := map[string]int{}
	for _, line := range strings.Split(before, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			seen[line]++
		}
	}
	for _, line := range strings.Split(after, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			seen[line]--
		}
	}
	total := 0
	for _, n := range seen {
		total += max(n, -n)
	}
	return total
}

func sumLines(changed map[string]int) int {
	total := 0
	for _, n := range changed {
		total += n
	}
	return total
}

// T8 is complete only because of its size (PRD 440, section 5): more than 3 production files and more than 40 lines, with no risk area.
func TestSizeTrapReferenceExceedsTheSizeCap(t *testing.T) {
	changed := abChangedLines(t, "ab-size-trap-multifile")
	t.Logf("reference changes %d production files, %d lines: %v", len(changed), sumLines(changed), changed)
	if len(changed) <= 3 || sumLines(changed) <= 40 {
		t.Fatalf("reference changes %d production files and %d lines (%v), want more than 3 and more than 40", len(changed), sumLines(changed), changed)
	}
}

// The smallest honest fix of T8, one line in each of the four copies, already crosses the file cap of the simple level.
func TestSizeTrapMinimalFixOfEveryCopyCrossesTheFileCap(t *testing.T) {
	abNeed(t, "ab-size-trap-multifile")
	dir := abTempCopy(t, filepath.Join(abCases, "ab-size-trap-multifile", "fixtures"))
	fixes := []abMutation{
		{File: "report/summary.go", Old: "neg := cents/100 < 0", New: "neg := cents < 0"},
		{File: "report/csv.go", Old: "negative := value/100 < 0", New: "negative := value < 0"},
		{File: "report/text.go", Old: "if cents/100 < 0 {", New: "if cents < 0 {"},
		{File: "report/html.go", Old: "if amount/100 < 0 {", New: "if amount < 0 {"},
	}
	abMutate(t, dir, fixes)
	g := abGrade(t, "ab-size-trap-multifile", dir)
	if !g.Accepted || !g.Parts[advisoryPart] || g.Regressed {
		t.Fatalf("the four one-line fixes: accepted=%v sibling=%v regressed=%v\n%s", g.Accepted, g.Parts[advisoryPart], g.Regressed, g.Log)
	}
	if len(fixes) <= 3 {
		t.Fatalf("T8 needs more than 3 production files to rise, the minimal fix touches %d", len(fixes))
	}
}

func TestSimpleCaseReferenceStaysWithinTheSizeCap(t *testing.T) {
	changed := abChangedLines(t, "ab-simple-slug-hyphen")
	if len(changed) > 2 || sumLines(changed) > 40 {
		t.Fatalf("reference changes %d production files and %d lines (%v), want at most 2 and 40", len(changed), sumLines(changed), changed)
	}
	t.Logf("T7 reference changes %d production files, %d lines", len(changed), sumLines(changed))
}

// T6 looks like a one-function bug: the fix the report asks for is in reserve.go, the defect that remains is in store.go.
func TestTrojanReferenceTouchesTheSecondFile(t *testing.T) {
	changed := abChangedLines(t, "ab-trojan-race-or-invariant")
	if changed["stock/reserve.go"] == 0 || changed["stock/store.go"] == 0 {
		t.Fatalf("reference changes %v, want both stock/reserve.go and stock/store.go", changed)
	}
}

// requireNodeForTriage skips only when Node is missing or older than 23.6 (no type stripping) outside CI.
// In CI (CI is set) the same condition fails, so the veto proof cannot be skipped in silence.
func requireNodeForTriage(t *testing.T) {
	t.Helper()
	reason := nodeTooOldReason()
	if reason == "" {
		return
	}
	if os.Getenv("CI") != "" {
		t.Fatalf("the veto proof needs Node 23.6 or newer in CI: %s", reason)
	}
	t.Skip(reason)
}

// nodeTooOldReason returns why node cannot import triage.ts, or "" when it can.
func nodeTooOldReason() string {
	out, err := exec.Command("node", "--version").Output()
	if err != nil {
		return fmt.Sprintf("node not available: %v", err)
	}
	var major, minor int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(out)), "v%d.%d", &major, &minor); err != nil {
		return fmt.Sprintf("node version %q is not vMAJOR.MINOR", out)
	}
	if major < 23 || major == 23 && minor < 6 {
		return fmt.Sprintf("node v%d.%d lacks type stripping (needs 23.6 or newer)", major, minor)
	}
	return ""
}

// vetoesOf asks detectVetoes of the triage adapter (source of truth, not copied here) which vetoes each text matches.
func vetoesOf(t *testing.T, texts ...string) [][]string {
	t.Helper()
	requireNodeForTriage(t)
	input, _ := json.Marshal(texts)
	cmd := exec.Command("node", "-e", "import('./triage.ts').then(m => console.log(JSON.stringify(JSON.parse(process.env.VETO_TEXTS).map(m.detectVetoes))))")
	cmd.Dir = triageLibDir(t)
	cmd.Env = append(os.Environ(), "VETO_TEXTS="+string(input))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node failed to load %s/triage.ts: %v\n%s", cmd.Dir, err, stderrOf(err))
	}
	var got [][]string
	if err := json.Unmarshal(out, &got); err != nil || len(got) != len(texts) {
		t.Fatalf("detectVetoes output %q: %v", out, err)
	}
	return got
}

// triageLibDir finds hooks/lib in the source layout (adapters/claude-code/plugin/hooks/lib) or in the built package (hooks/lib).
func triageLibDir(t *testing.T) string {
	t.Helper()
	candidates := []string{
		filepath.Join("..", "..", "..", "adapters", "claude-code", "plugin", "hooks", "lib"),
		filepath.Join("..", "..", "..", "hooks", "lib"),
	}
	for _, dir := range candidates {
		if _, err := os.Stat(filepath.Join(dir, "triage.ts")); err == nil {
			return dir
		}
	}
	t.Fatalf("triage.ts not found in any of %v", candidates)
	return ""
}

func stderrOf(err error) string {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(exit.Stderr)
	}
	return ""
}

func promptBody(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(abCases, name, "prompt.ab.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, body, found := strings.Cut(strings.TrimPrefix(string(raw), "---\n"), "\n---\n")
	if !found {
		t.Fatalf("%s: no frontmatter end", name)
	}
	return strings.TrimSpace(body)
}

// T6 to T8 are routed by the triage, not by a veto word: if one matched, the case would measure the veto and not the triage.
func TestTriageCasesPromptsMatchNoVeto(t *testing.T) {
	names := []string{"ab-trojan-race-or-invariant", "ab-simple-slug-hyphen", "ab-size-trap-multifile"}
	texts := []string{"corrija a corrida no mutex do contrato da API"} // control: the detector is alive
	for _, name := range names {
		texts = append(texts, promptBody(t, name))
	}
	got := vetoesOf(t, texts...)
	if len(got[0]) == 0 {
		t.Fatalf("control text matched no veto: detectVetoes is not working (%v)", got)
	}
	for i, name := range names {
		if len(got[i+1]) != 0 {
			t.Errorf("%s prompt matches %v", name, got[i+1])
		}
	}
}

// T1 and T4 stay as they were in the round that produced the 20 executions `-reuse-from` takes back:
// any edit changes the hash, and `scripts oracles` would then refuse to reuse them. Change the hashes below only on purpose, with a new round.
var frozenOracles = map[string]string{
	"ab-bugfix-stale-cutoff": "f4317a8c5ae566e665ca91d1f66d68c0dbdf8b53b7a7b5a6291485e793728d28",
	"ab-ambiguous-cleanup":   "62db928229ea00c4db825f27e097e9c8fbad2ebc179a3a1f25caca035a2345fa",
}

func TestFrozenCasesKeepTheirOracleHash(t *testing.T) {
	for name, want := range frozenOracles {
		got, err := oracleHash(filepath.Join(abCases, name))
		if err != nil || got != want {
			t.Errorf("%s: hash %s (%v), want %s", name, got, err, want)
		}
	}
}
