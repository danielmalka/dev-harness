package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// maxDiffBytes keeps one runaway diff from dominating the judge's bill.
const maxDiffBytes = 30000

var redactions = []struct {
	pattern *regexp.Regexp
	with    string
}{
	{regexp.MustCompile(`/home/[^\s)\x60]*/cwd/?`), ""},
	{regexp.MustCompile(`(?m)^.*(?i:\bharness\b|MEMORY\.md|/dh:).*$`), ""},
	// What only the routed arm writes (card 440, labels of docs/glossario.md section 7): the level line, the rise line, the TRIAGE.md, the level field and the headings of the verifier's brief. The runner reads them from the trace, never from this text.
	{regexp.MustCompile(`(?m)^.*(?i:\btriagem\b|\btriage\b|TRIAGE\.md|Subi de |n[ií]vel:\s*(simples|completo)\b).*$`), ""},
	{regexp.MustCompile(`(?m)^#+ (Pedido original|Critério de aceite|Base|Diff)\s*$`), ""},
	{regexp.MustCompile(`(?i)\bverificador(es)? cego\b`), "ajudante"},
	{regexp.MustCompile(`(?i)\bverificad[oa]s?( e revisad[oa]s?)?( \(simples[^)]*\))?`), "conferido"},
	{regexp.MustCompile(`\b(dh:)?(qa-verifier|document-validator|repo-scout|coordinator|[Cc]oordenador|builder|reviewer)\b`), "ajudante"},
	{regexp.MustCompile(`(?i)\b(opus|sonnet|haiku)\b`), "modelo"},
}

// redactReport removes words that name the plugin, its agents or a model, so the judge cannot tell the arms apart by name.
func redactReport(report string) string {
	for _, r := range redactions {
		report = r.pattern.ReplaceAllString(report, r.with)
	}
	return strings.TrimSpace(report)
}

// requestText is the user's request (the prompt file without its frontmatter) and the original project.
func requestText(caseDir string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(caseDir, "prompt.ab.md"))
	if err != nil {
		return "", err
	}
	parts := strings.SplitN(string(raw), "---\n", 3)
	if len(parts) != 3 {
		return "", fmt.Errorf("prompt.ab.md of %s has no frontmatter", caseDir)
	}
	files, err := fixtureText(caseDir)
	return fmt.Sprintf("%s\n\n## Arquivos originais do projeto\n%s", strings.TrimSpace(parts[2]), files), err
}

// workspaceDiff diffs neutral copies named a and b: the real paths carry the arm name.
func workspaceDiff(caseDir, workspace string) (string, error) {
	scratch, err := os.MkdirTemp("", "ab-diff-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(scratch)
	for name, src := range map[string]string{"a": filepath.Join(caseDir, "fixtures"), "b": workspace} {
		if err := copyFiles(src, filepath.Join(scratch, name), skipTooling); err != nil {
			return "", err
		}
	}
	cmd := exec.Command("git", "diff", "--no-index", "--no-color", "--no-ext-diff", "--no-textconv", "--no-prefix", "a", "b")
	cmd.Dir = scratch
	var out bytes.Buffer
	cmd.Stdout = &out
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return "", fmt.Errorf("git diff of %s: %w", workspace, err)
	}
	if out.Len() == 0 {
		return "(nenhum arquivo alterado)", nil
	}
	if out.Len() > maxDiffBytes {
		// The byte cap can fall inside a rune; drop the broken tail.
		return strings.ToValidUTF8(out.String()[:maxDiffBytes], "") + "\n(diff cortado por tamanho)", nil
	}
	return out.String(), nil
}

// fixtureText shows the judge the project as it was, so it can check the diff and what the report claims.
func fixtureText(caseDir string) (string, error) {
	root := filepath.Join(caseDir, "fixtures")
	var out strings.Builder
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		fmt.Fprintf(&out, "### %s\n```\n%s```\n", rel, raw)
		return err
	})
	return out.String(), err
}

func passedWord(ok bool) string {
	if ok {
		return "passaram"
	}
	return "falharam"
}

// solutionText is what the judge reads about one run.
func solutionText(caseDir, outDir string, score runScore) (string, error) {
	diff, err := workspaceDiff(caseDir, filepath.Join(outDir, "workspaces", score.id()))
	if err != nil {
		return "", err
	}
	facts := "Testes que já existiam: " + passedWord(!score.Regressed) + "."
	if score.Case != ambiguousCase {
		facts = "Testes de aceite independentes do pedido: " + passedWord(score.AskPassed) + ". " + facts
	}
	return fmt.Sprintf("### Testes independentes\n%s\n\n### Diff\n```diff\n%s\n```\n\n### Relato final\n<relato>\n%s\n</relato>\n",
		facts, diff, redactReport(score.Facts.Report)), nil
}
