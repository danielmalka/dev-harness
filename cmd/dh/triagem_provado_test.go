package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const provadoYAML = "review_guide: REVIEW.md\ncommands:\n  test:\n    value: exit 0\n  lint:\n    value: null\n  build:\n    value: \"exit 0\"\n  run:\n    value: exit 0\n"
const provadoCriterio = "# Critério\n\n1. Quando A, então B. prova: test\n2. Quando C,\n   então D. prova: build\n"

// provadoCase starts a task the way the coordinator does (antes with a criterion), lets `change` play the builder and returns the
// pack dir and the output of `depois --id`.
func provadoCase(t *testing.T, yaml, guide, criterio, forced string, change func(repo string)) (repo, dir, out string, triage string) {
	t.Helper()
	repo, triage = triagemRepoWith(t, yaml, guide)
	crit := filepath.Join(t.TempDir(), "criterio.md")
	os.WriteFile(crit, []byte(criterio), 0o600)
	args := []string{"triagem", "antes", "--id", "T-P", "--base", "HEAD", "--criterio", crit, "--pedido-stdin"}
	if forced != "" {
		args = append(args, "--forcado", forced)
	}
	code, o, e := dhIn("pedido", args...)
	if code != 0 {
		t.Fatalf("antes: %s", e)
	}
	dir = field(o, "pacote")
	change(repo)
	code, out, e = dhIn("", "triagem", "depois", dir, "--id", "T-P")
	if code != 0 {
		t.Fatalf("depois: %s", e)
	}
	return
}

func smallChange(repo string) {
	os.WriteFile(filepath.Join(repo, "a.go"), []byte("package a\n\nvar x = 1\n"), 0o644)
}

func hasVerdict(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "veredito.txt"))
	return err == nil
}

// Conditions 1 to 4 hold: `depois` dispenses the qa-verifier and seals the verdict; `fim` writes `provado`, the pack is cleaned.
func TestProvadoHappyPath(t *testing.T) {
	_, dir, out, triage := provadoCase(t, provadoYAML, triagemGuide, provadoCriterio, "", smallChange)
	if !strings.Contains(out, "dispensa do qa-verifier: sim (selo provado") || !hasVerdict(dir) {
		t.Fatalf("not dispensed:\n%s", out)
	}
	v, _ := os.ReadFile(filepath.Join(dir, "veredito.txt"))
	for _, want := range []string{"veredito: provado\n", "id: T-P\n", "provas: build, test\n", "gate: test -> 0\n"} {
		if !strings.Contains(string(v), want) {
			t.Errorf("verdict lacks %q:\n%s", want, v)
		}
	}
	if m, _ := os.ReadFile(filepath.Join(dir, "MANIFEST.sha256")); !strings.Contains(string(m), "  veredito.txt\n") {
		t.Errorf("the verdict is not in the MANIFEST:\n%s", m)
	}
	if code, _, e := dhIn("", "triagem", "fim", dir, "--id", "T-P", "--nivel-final", "simples", "--resultado", "provado"); code != 0 {
		t.Fatalf("fim: %s", e)
	}
	rows := triagemCells(t, triage)
	if last := rows[len(rows)-1]; last[3] != "simples" || last[8] != "provado" || last[7] != "—" {
		t.Errorf("final row: %v", last)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("pack not cleaned")
	}
}

// Each condition that fails leaves the flow as it was: one blind qa-verifier, no verdict, and `fim` refuses `provado`.
func TestProvadoFailuresKeepTheCurrentFlow(t *testing.T) {
	critGuide := "# G\n\n## Caminhos críticos\n\n- `internal/crit/**`: x.\n"
	big := func(repo string) {
		os.WriteFile(filepath.Join(repo, "a.go"), []byte(strings.Repeat("var x = 1\n", 41)), 0o644)
	}
	for _, c := range []struct {
		name, yaml, guide, criterio, forced, want string
		change                                    func(string)
	}{
		{"item without mark", provadoYAML, triagemGuide, "1. Quando A, então B. prova: test\n2. Quando C, então D.\n", "", "item 2 sem prova:", smallChange},
		{"unknown key", provadoYAML, triagemGuide, "1. Quando A, então B. prova: coverage\n", "", `chave "coverage" desconhecida`, smallChange},
		{"null key", provadoYAML, triagemGuide, "1. Quando A, então B. prova: lint\n", "", `chave "lint" desconhecida ou nula`, smallChange},
		{"not a gate key", provadoYAML, triagemGuide, "1. Quando A, então B. prova: run\n", "", `chave "run"`, smallChange},
		{"no items", provadoYAML, triagemGuide, "Quando A, então B. prova: test\n", "", "sem itens numerados", smallChange},
		{"red gate", strings.Replace(provadoYAML, "value: \"exit 0\"", "value: \"exit 3\"", 1), triagemGuide, provadoCriterio, "", "build saiu 3", smallChange},
		{"red gate not cited", strings.Replace(provadoYAML, "value: \"exit 0\"", "value: \"exit 3\"", 1), triagemGuide, "1. Quando A, então B. prova: test\n", "", "build saiu 3", smallChange},
		{"forced simples", provadoYAML, triagemGuide, provadoCriterio, "simples", "forçado", smallChange},
		{"size", provadoYAML, triagemGuide, provadoCriterio, "", "tamanho acima do limite", big},
		{"path veto", provadoYAML, triagemGuide, provadoCriterio, "", "V2", func(r string) { os.WriteFile(filepath.Join(r, "x.sql"), []byte("x\n"), 0o644) }},
		{"word veto", provadoYAML, triagemGuide, provadoCriterio, "", "V1", func(r string) { os.WriteFile(filepath.Join(r, "a.go"), []byte("var token = 1\n"), 0o644) }},
		{"critical path", provadoYAML, critGuide, provadoCriterio, "", "caminho crítico sim (internal/crit/**)", func(r string) {
			os.MkdirAll(filepath.Join(r, "internal", "crit"), 0o755)
			os.WriteFile(filepath.Join(r, "internal", "crit", "a.go"), []byte("package c\n"), 0o644)
		}},
		{"guide unreadable at base", strings.Replace(provadoYAML, "REVIEW.md", "MISSING.md", 1), triagemGuide, provadoCriterio, "", "guia ilegível na base", smallChange},
		{"guide edited", provadoYAML, triagemGuide, provadoCriterio, "", "o diff toca REVIEW.md", func(r string) { os.WriteFile(filepath.Join(r, "REVIEW.md"), []byte("# sem globs\n"), 0o644) }},
		{"project.yaml edited", provadoYAML, triagemGuide, provadoCriterio, "", "o diff toca .harness/project.yaml", func(r string) {
			os.WriteFile(filepath.Join(r, ".harness", "project.yaml"), []byte(provadoYAML+"# x\n"), 0o644)
		}},
		{"empty diff", provadoYAML, triagemGuide, provadoCriterio, "", "diff vazio", func(string) {}},
		{"triage off", "triage: off\n" + provadoYAML, triagemGuide, provadoCriterio, "", "triage: off", smallChange},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, dir, out, _ := provadoCase(t, c.yaml, c.guide, c.criterio, c.forced, c.change)
			if !strings.Contains(out, "dispensa do qa-verifier: não (") || !strings.Contains(out, c.want) || !strings.Contains(out, "despache 1 qa-verifier cego") || hasVerdict(dir) {
				t.Fatalf("want a refusal naming %q:\n%s", c.want, out)
			}
			if code, _, _ := dhIn("", "triagem", "fim", dir, "--id", "T-P", "--nivel-final", "simples", "--resultado", "provado"); code == 0 {
				t.Errorf("fim must refuse provado without a verdict")
			}
		})
	}
}

// Without review_guide but with a REVIEW.md in the base, V5 cannot be judged: `não verificado` and no `provado` (ADR-022 amendment).
func TestProvadoWithoutReviewGuideKeyButWithReviewMd(t *testing.T) {
	_, _, out, _ := provadoCase(t, strings.Replace(provadoYAML, "review_guide: REVIEW.md\n", "", 1), triagemGuide, provadoCriterio, "", smallChange)
	if !strings.Contains(out, "caminho crítico tocado: não verificado") || !strings.Contains(out, "dispensa do qa-verifier: não") || strings.Contains(out, "selo provado") {
		t.Errorf("REVIEW.md without key:\n%s", out)
	}
}

// No key and no REVIEW.md in the base: no guide, no stop.
func TestCriticalPathsWithoutAnyGuide(t *testing.T) {
	repo, _ := pcRepo(t)
	wd, _ := os.Getwd()
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	if got := criticalPaths("", "HEAD", nil); got != "não" {
		t.Errorf("got %q", got)
	}
}

// The mark is the whole key: `test-e2e` and `test:unit` are not `test`.
func TestProvaMarkReadsTheWholeKey(t *testing.T) {
	gates := map[string]string{"test": "t", "test-e2e": "e", "test:unit": "u"}
	k, why := provaKeys([]byte("1. a prova: test-e2e\n2. b prova: test:unit.\n3. c prova: test,\n"), gates)
	if len(why) != 0 || strings.Join(k, ",") != "test,test-e2e,test:unit" {
		t.Errorf("keys %v %v", k, why)
	}
	_, why = provaKeys([]byte("1. a prova: test-e2e\n"), map[string]string{"test": "t"})
	if len(why) != 1 || !strings.Contains(why[0], `"test-e2e"`) {
		t.Errorf("prefix matched: %v", why)
	}
}

// os.Link failing for a reason other than "exists" falls back to O_EXCL: still one header, then rows append.
func TestAppendTriageRowLinkUnsupported(t *testing.T) {
	old := linkFile
	linkFile = func(string, string) error { return errors.New("operation not supported") }
	defer func() { linkFile = old }()
	p := filepath.Join(t.TempDir(), "T", "TRIAGE.md")
	for i := 0; i < 2; i++ {
		if err := appendTriageRow(p, []string{"r"}); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(p)
	if strings.Count(string(got), "| data |") != 1 || strings.Count(string(got), "| r |") != 2 {
		t.Errorf("header or rows:\n%s", got)
	}
}

// The O_EXCL winner has created the file but not written yet: the loser sees it empty, waits, and does not write a second header.
func TestAppendTriageRowWaitsForTheCreatorOfAnEmptyFile(t *testing.T) {
	old := linkFile
	linkFile = func(string, string) error { return errors.New("operation not supported") }
	defer func() { linkFile = old }()
	p := filepath.Join(t.TempDir(), "TRIAGE.md")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(30 * time.Millisecond)
		os.WriteFile(p, []byte(triageHeader+"| w |\n"), 0o644)
	}()
	if err := appendTriageRow(p, []string{"r"}); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if strings.Count(string(got), "| data |") != 1 || strings.Count(string(got), "| r |") != 1 || strings.Count(string(got), "| w |") != 1 {
		t.Errorf("header or rows:\n%s", got)
	}
}

// The verdict is bound to the task, the pack and the tree: a second `depois` without --id clears it, a tree edited after it, a
// result mixed with another word, a rise or a level other than simples are refused by `fim`; "aprovado" is an ordinary result.
func TestProvadoFimGuards(t *testing.T) {
	_, dir, _, triage := provadoCase(t, provadoYAML, triagemGuide, provadoCriterio, "", smallChange)
	fim := func(extra ...string) int {
		code, _, _ := dhIn("", append([]string{"triagem", "fim", dir, "--id", "T-P", "--nivel-final", "simples"}, extra...)...)
		return code
	}
	for _, r := range []string{"provado e verificado", "verificado, provado", "provado!"} {
		if fim("--resultado", r) == 0 {
			t.Errorf("%q must be refused", r)
		}
	}
	if fim("--resultado", "provado", "--subida", "tocou hooks/x") == 0 {
		t.Errorf("provado with a rise must be refused")
	}
	if code, _, _ := dhIn("", "triagem", "fim", dir, "--id", "T-P", "--nivel-final", "completo", "--resultado", "provado"); code == 0 {
		t.Errorf("provado at nivel completo must be refused")
	}
	// the tree changes after the verdict: the pack no longer checks out
	os.WriteFile("a.go", []byte("package a\n\nvar x = 2\n"), 0o644)
	if fim("--resultado", "provado") == 0 {
		t.Errorf("a tree edited after depois must not be provado")
	}
	os.WriteFile("a.go", []byte("package a\n\nvar x = 1\n"), 0o644)
	if fim("--resultado", "aprovado") != 0 {
		t.Fatalf("aprovado is an ordinary result")
	}
	if rows := triagemCells(t, triage); rows[len(rows)-1][8] != "aprovado" {
		t.Errorf("row: %v", rows[len(rows)-1])
	}
}

func TestProvadoSecondPassClearsTheVerdict(t *testing.T) {
	_, dir, _, _ := provadoCase(t, provadoYAML, triagemGuide, provadoCriterio, "", smallChange)
	if !hasVerdict(dir) {
		t.Fatal("first pass must dispense")
	}
	os.WriteFile("hooks.json", []byte("{}\n"), 0o644) // the builder returned with a veto
	code, out, _ := dhIn("", "triagem", "depois", dir, "--id", "T-P")
	if code != 0 || hasVerdict(dir) || !strings.Contains(out, "dispensa do qa-verifier: não") {
		t.Errorf("second pass kept the verdict:\n%s", out)
	}
	if code, _, _ := dhIn("", "triagem", "depois", dir); code != 0 || hasVerdict(dir) {
		t.Errorf("without --id nothing is dispensed")
	}
}

// --sinais reads the tree against the base and writes nothing; --pr alone (no dir) serves item 9 of the coordinator.
func TestTriagemReadOnlyModes(t *testing.T) {
	repo, _ := triagemRepo(t)
	os.MkdirAll(filepath.Join(repo, "hooks"), 0o755)
	os.WriteFile(filepath.Join(repo, "hooks", "h.ts"), []byte("x\n"), 0o644)
	code, out, e := dhIn("", "triagem", "depois", "--sinais", "HEAD")
	if code != 0 {
		t.Fatalf("--sinais: %s", e)
	}
	for _, want := range []string{"arquivos: 1, linhas: 1", "dentro do limite", "V4 (caminho hooks/h.ts)", "caminho crítico tocado: sim (hooks/**)", "gate: não rodado (--sinais)"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "pacote:") || strings.Contains(out, "dispensa") {
		t.Errorf("read-only mode must not touch a pack:\n%s", out)
	}
	triagemGit(t, repo, "add", "-A")
	triagemGit(t, repo, "commit", "-q", "-m", "change")
	if _, out, _ = dhIn("", "triagem", "depois", "--pr", "HEAD~1"); !strings.Contains(out, "caminho crítico tocado: sim (hooks/**)") {
		t.Errorf("--pr without a dir:\n%s", out)
	}
	if code, _, _ := dhIn("", "triagem", "depois", "--sinais", "no-such-ref"); code == 0 {
		t.Errorf("git that does not answer must fail")
	}
}

// Parity with the table the mod used to keep (T11 to T15 of triage.engine.test.ts): the Go lists are now the only ones.
func TestSizeAndVetoParityWithTheOldModTable(t *testing.T) {
	rises := func(files []fileSig, added []addedLine) bool {
		size, v := sizeAndVetoes(files, added)
		return strings.Contains(size, "acima do limite") || len(v) > 0
	}
	f := func(p string, n int) fileSig { return fileSig{p, n, kindOf(p)} }
	for name, c := range map[string]struct {
		files []fileSig
		added []addedLine
		want  bool
	}{
		"2x20 production":   {[]fileSig{f("a.go", 20), f("b.go", 20)}, nil, false},
		"41 lines":          {[]fileSig{f("a.go", 20), f("b.go", 21)}, nil, true},
		"4 files":           {[]fileSig{f("a.go", 1), f("b.go", 1), f("c.go", 1), f("d.go", 1)}, nil, true},
		"2 text":            {[]fileSig{f("a.md", 20), f("b.md", 20)}, nil, false},
		"3 text":            {[]fileSig{f("a.md", 1), f("b.md", 1), f("c.md", 1)}, nil, true},
		"41 text":           {[]fileSig{f("a.md", 41)}, nil, true},
		"tests not counted": {[]fileSig{f("a_test.go", 500), f("b_test.go", 500), f("c_test.go", 5), f("d_test.go", 5)}, nil, false},
		"mixed":             {[]fileSig{f("a.go", 38), f("x.md", 38)}, nil, false},
		"comment only":      {[]fileSig{f("a.ts", 41)}, []addedLine{{"a.ts", "// only a comment"}}, true},
		"migration":         {[]fileSig{f("db/migrations/001.sql", 1)}, nil, true},
		"prisma":            {[]fileSig{f("schema.prisma", 1)}, nil, true},
		"hooks":             {[]fileSig{f("adapters/claude-code/plugin/hooks/panel.ts", 1)}, nil, true},
		"contract":          {[]fileSig{f("docs/contrato.md", 1)}, nil, true},
		"dockerfile":        {[]fileSig{f("Dockerfile", 1)}, nil, true},
		"tf":                {[]fileSig{f("infra/main.tf", 1)}, nil, true},
		"plain":             {[]fileSig{f("src/main.go", 1), f("docs/guia.md", 1), f("README.md", 1), f("internal/migrator.go", 1)}, nil, false},
		"plural credential": {[]fileSig{f("a.go", 1)}, []addedLine{{"a.go", "x := credentials"}}, true},
		"mutexes":           {[]fileSig{f("a.go", 1)}, []addedLine{{"a.go", "var mutexes"}}, true},
		"spawnWorker":       {[]fileSig{f("a.go", 1)}, []addedLine{{"a.go", "go func() { spawnWorker() }"}}, true},
		"clean line":        {[]fileSig{f("a.go", 1)}, []addedLine{{"a.go", "x := 1"}}, false},
		"V5-V7 words":       {[]fileSig{f("a.go", 1)}, []addedLine{{"a.go", "refactor"}}, false},
	} {
		if got := rises(c.files, c.added); got != c.want {
			t.Errorf("%s: rises = %v, want %v", name, got, c.want)
		}
	}
}

func TestCriterioItemsAndAppend(t *testing.T) {
	items := criterioItems("# T\n\n1. a\n   cont. prova: test\n\n   not part\n2) b prova: build prova: lint\n")
	if len(items) != 2 || !strings.Contains(items[0], "cont. prova: test") || strings.Contains(items[0], "not part") {
		t.Errorf("items: %q", items)
	}
	if k, why := provaKeys([]byte("1. x prova: build prova: test\n"), map[string]string{"test": "t", "build": "b"}); len(why) != 0 || strings.Join(k, ",") != "build,test" {
		t.Errorf("keys %v %v", k, why)
	}
	if provadoWord.MatchString("aprovado") || !provadoWord.MatchString("selo: provado.") {
		t.Errorf("provado must be a whole word")
	}
	// O_APPEND: the bytes already in the file are never rewritten, and a missing final newline is closed
	p := filepath.Join(t.TempDir(), "T", "TRIAGE.md")
	if err := appendTriageRow(p, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(p)
	if !strings.HasPrefix(string(first), triageHeader) {
		t.Errorf("no header: %q", first)
	}
	os.WriteFile(p, append(first, []byte("| solto |")...), 0o644)
	if err := appendTriageRow(p, []string{"c"}); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if !strings.HasPrefix(string(got), string(first)+"| solto |\n| c |") {
		t.Errorf("rewritten or not closed: %q", got)
	}
}

// The mod reads two lines of `--sinais` (hooks/lib/triage.ts, lockFromSignals): the literals here are the ones its tests use.
func TestSinaisLinesTheModReads(t *testing.T) {
	repo, _ := triagemRepo(t)
	os.MkdirAll(filepath.Join(repo, "hooks"), 0o755)
	os.WriteFile(filepath.Join(repo, "hooks", "h.ts"), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "a.go"), []byte(strings.Repeat("var x = 1\n", 41)), 0o644)
	os.WriteFile(filepath.Join(repo, "big.bin"), make([]byte, bigFile), 0o644) // untracked and too big to read: counts as past the ceiling
	_, out, _ := dhIn("", "triagem", "depois", "--sinais", "HEAD")
	want := "tamanho: produção 3 arquivos, 1042 linhas; texto 0 arquivos, 0 linhas; acima do limite (produção 3 arquivos e 40 linhas, texto 2 e 40)\n"
	if !strings.Contains(out, want) || !strings.Contains(out, "vetos: V4 (caminho hooks/h.ts)\n") {
		t.Errorf("signal lines changed:\n%s", out)
	}
}

// Two writers on a new TRIAGE.md: exactly one header, every row kept (O_EXCL creates with the header, the loser appends).
func TestAppendTriageRowConcurrentCreate(t *testing.T) {
	p := filepath.Join(t.TempDir(), "T", "TRIAGE.md")
	done := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() { done <- appendTriageRow(p, []string{"r"}) }()
	}
	for i := 0; i < 8; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(p)
	if strings.Count(string(got), "| data |") != 1 || strings.Count(string(got), "| r |") != 8 {
		t.Errorf("header or rows lost:\n%s", got)
	}
}
