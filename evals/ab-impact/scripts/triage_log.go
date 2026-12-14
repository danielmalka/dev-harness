package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const triageLogName = "TRIAGE.md"

// triageSummary is what the runner reads from the TRIAGE.md the coordinator wrote (.skills/triage/SKILL.md, section "Registro").
// Columns, 0-based: 6 forced by the owner, 7 rise after the diff, 8 verifier result, 10 hash of the verifier brief.
type triageSummary struct {
	Found     bool
	Forced    bool
	Rose      bool
	BriefHash string
	Proved    bool // column 8 (verifier result) says `provado`: the proof by command, no verifier (ADR-022)
}

// isNoRise tells the "subida pós-diff" cells that mean the level did not rise: the "—" the skill asks for, an empty cell
// and "não" in any case, with or without the accent (pilot 3 of card 440 wrote "não" and the runner counted a rise).
func isNoRise(cell string) bool {
	switch strings.NewReplacer("ã", "a", "Ã", "a").Replace(strings.ToLower(strings.TrimSpace(cell))) {
	case "—", "", "nao":
		return true
	}
	return false
}

func readTriageSummary(path string) (triageSummary, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return triageSummary{}, nil
	}
	if err != nil {
		return triageSummary{}, err
	}
	summary := triageSummary{Found: true}
	for _, line := range strings.Split(string(raw), "\n") {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) < 12 || strings.TrimSpace(cells[0]) == "data" || strings.HasPrefix(strings.TrimSpace(cells[0]), "---") {
			continue
		}
		cell := func(i int) string { return strings.TrimSpace(cells[i]) }
		summary.Forced = summary.Forced || strings.HasPrefix(cell(6), "sim")
		summary.Rose = summary.Rose || !isNoRise(cell(7))
		summary.Proved = summary.Proved || provadoWord.MatchString(cell(8))
		if cell(10) != "—" && cell(10) != "" {
			summary.BriefHash = cell(10)
		}
	}
	return summary, nil
}

// briefAudit is the leak check of one simples run: the brief the verifier got must be the one whose hash the coordinator
// recorded, and must hold only the four sections of the template. It reads TRIAGE.md, not what the model says about itself.
// A hash cell that is not a sha256 cannot be compared: it is BadFormat (a slip of the coordinator), never a Leak.
type briefAudit struct {
	Audited   bool
	Leak      string // empty when the brief is clean
	BadFormat string // empty when the hash cell is a sha256; otherwise what was wrong
}

var (
	briefSections = []string{"## Pedido original", "## Critério de aceite", "## Base", "## Diff"}
	sha256Hex     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func auditBrief(briefs []string, summary triageSummary) briefAudit {
	recorded := strings.ToLower(summary.BriefHash)
	switch {
	case !summary.Found:
		return briefAudit{Leak: "sem TRIAGE.md"}
	case !sha256Hex.MatchString(recorded):
		return briefAudit{BadFormat: badHashReason(summary.BriefHash)}
	case len(briefs) == 0:
		return briefAudit{Audited: true, Leak: "nenhum brief do qa-verifier no traço"}
	}
	for _, brief := range briefs {
		// The blind pack pointer (card 440 phase 2) carries the hash itself: the MANIFEST sha the coordinator records.
		if manifest, ok := pointerManifest(brief); ok && manifest == recorded {
			return briefAudit{Audited: true}
		}
		if briefHashMatches(brief, recorded) {
			return briefAudit{Audited: true, Leak: templateLeak(brief)}
		}
	}
	return briefAudit{Audited: true, Leak: "nenhum brief do traço tem o hash do TRIAGE.md"}
}

func badHashReason(cell string) string {
	if cell == "" {
		return "TRIAGE.md sem hash do brief (só \"—\" ou vazio)"
	}
	return fmt.Sprintf("hash do brief %q não é um sha256 de 64 hex", cell)
}

// briefHashMatches accepts the brief as sent, without its edge whitespace, or with the one newline a heredoc adds:
// whitespace at the edges cannot hide a leaked section, and the skill's hashing command cannot always avoid it.
func briefHashMatches(brief, recorded string) bool {
	trimmed := strings.TrimSpace(brief)
	for _, text := range []string{brief, trimmed, trimmed + "\n"} {
		if fmt.Sprintf("%x", sha256.Sum256([]byte(text))) == recorded {
			return true
		}
	}
	return false
}

func templateLeak(brief string) string {
	found := []string{}
	for _, line := range strings.Split(brief, "\n") {
		if strings.HasPrefix(line, "## ") {
			found = append(found, strings.TrimSpace(line))
		}
	}
	if strings.Join(found, "|") != strings.Join(briefSections, "|") {
		return fmt.Sprintf("seções do brief %q, esperado %q", found, briefSections)
	}
	return ""
}

// copyTriageLog keeps the first TRIAGE.md found in the roots next to the trace. A run that wrote none leaves nothing.
// A root that cannot be walked is not "no file": when nothing was found, the first such error is returned so the caller can say the search was incomplete.
func copyTriageLog(dst string, roots ...string) error {
	var walkErr error
	for _, root := range roots {
		var found string
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && found == "" && !entry.IsDir() && entry.Name() == triageLogName {
				found = path
			}
			if err != nil && !errors.Is(err, fs.ErrNotExist) && walkErr == nil {
				walkErr = fmt.Errorf("search for %s under %s: %w", triageLogName, root, err)
			}
			return nil
		})
		if err != nil && walkErr == nil {
			walkErr = err
		}
		if found != "" {
			return copyOne(found, dst)
		}
	}
	return walkErr
}
