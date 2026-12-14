package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/danielmalka/dev-harness/internal/blindpack"
)

// `dh triagem depois`: the diff signals (size, vetoes V1 to V4 and V8), V5 read from the base and the gate (PRD-037 C).

type fileSig struct {
	path  string
	lines int
	kind  string // production, text or test
}
type addedLine struct{ path, line string }

var (
	testPath = regexp.MustCompile(`(?i)(^|/)(tests?|__tests__|testdata|fixtures)/|\.(test|spec)\.[a-z]+$|_test\.[a-z]+$|(^|/)test_[^/]*\.py$`)
	textPath = regexp.MustCompile(`(?i)\.(md|html?|txt)$|(^|/)(\.gitignore|\.dockerignore|\.npmignore)$`)
	// Same lists as the mod's lockFromDiff (hooks/lib/triage.ts, PRD 440 section 3.3); the mod keeps its copy until PRD-037 D.
	pathVetoes = []struct {
		veto string
		re   *regexp.Regexp
	}{
		{"V2", regexp.MustCompile(`(?i)(^|/)(migrations?|migrate|schemas?|prisma|alembic)/|\.sql$|(^|/)schema\.[a-z]+$`)},
		{"V4", regexp.MustCompile(`^(\.agents|\.skills|\.commands|\.claude-plugin|templates|profiles)/|(^|/)hooks/|(^|/)hooks\.json$|^docs/contrato\.md$|(^|/)(PLAN|TASK|PRD)[^/]*\.md$|^docs/(prd|adr)/`)},
		{"V8", regexp.MustCompile(`(?i)(^|/)dockerfile|docker-compose|(^|/)compose\.ya?ml$|^\.github/workflows/|\.(tf|tfvars)$|(^|/)(terraform|k8s|kubernetes|helm|infra)/|\.gitlab-ci\.yml$`)},
	}
	wordVetoes = []struct {
		veto string
		re   *regexp.Regexp
	}{
		{"V1", regexp.MustCompile(`(?i)\b(credencia(?:l|is)|credentials?|tokens?|sql)\b`)},
		{"V3", regexp.MustCompile(`(?i)\b(exec(?:ve|file|sync)?|spawn\w*|mutex(?:es)?|goroutines?)\b`)},
	}
	numstatLine = regexp.MustCompile(`^(\d+|-)\t(\d+|-)\t(.+)$`)
	refOK       = regexp.MustCompile(`^[A-Za-z0-9][\w./~^@{}-]{0,99}$`)
)

const (
	prodFiles, textFiles, maxLines = 3, 2, 40
	bigFile                        = 256 * 1024
)

func kindOf(p string) string {
	switch {
	case testPath.MatchString(p):
		return "test"
	case textPath.MatchString(p):
		return "text"
	}
	return "production"
}

func gitOut(args ...string) (string, error) {
	var out, errb bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", triagemError("git " + strings.Join(args, " ") + ": " + strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// readDiff is the diff of the tree against base (untracked files read whole, as added), or with pr the diff base...HEAD.
// A binary file is one file with 0 lines; an untracked file above 256 KB counts as past the line ceiling and is not scanned.
func readDiff(base string, pr bool) (files []fileSig, added []addedLine, err error) {
	rng := base
	if pr {
		rng = base + "...HEAD"
	}
	num, err := gitOut("diff", "--numstat", "--no-renames", rng, "--")
	if err != nil {
		return
	}
	patch, err := gitOut("diff", "-U0", "--no-renames", rng, "--")
	if err != nil {
		return
	}
	for _, l := range strings.Split(num, "\n") {
		if m := numstatLine.FindStringSubmatch(l); m != nil {
			var a, d int
			fmt.Sscan(m[1], &a)
			fmt.Sscan(m[2], &d)
			files = append(files, fileSig{m[3], a + d, kindOf(m[3])})
		}
	}
	cur := ""
	for _, l := range strings.Split(patch, "\n") {
		if strings.HasPrefix(l, "+++ ") {
			cur = strings.TrimPrefix(strings.SplitN(l[4:], "\t", 2)[0], "b/")
		} else if strings.HasPrefix(l, "+") && cur != "" && cur != "/dev/null" {
			added = append(added, addedLine{cur, l[1:]})
		}
	}
	if pr {
		return
	}
	other, err := gitOut("ls-files", "--others", "--exclude-standard")
	if err != nil {
		return
	}
	for _, p := range strings.Split(other, "\n") {
		if p == "" {
			continue
		}
		body, rerr := os.ReadFile(p)
		n := 1000
		if rerr == nil && len(body) < bigFile {
			text := strings.TrimSuffix(string(body), "\n")
			n = 0
			if text != "" {
				n = strings.Count(text, "\n") + 1
			}
			for _, l := range strings.Split(string(body), "\n") {
				added = append(added, addedLine{p, l})
			}
		}
		files = append(files, fileSig{p, n, kindOf(p)})
	}
	return
}

func sizeAndVetoes(files []fileSig, added []addedLine) (size string, vetoes []string) {
	n, lines := map[string]int{}, map[string]int{}
	for _, f := range files {
		n[f.kind]++
		lines[f.kind] += f.lines
	}
	size = fmt.Sprintf("produção %d arquivos, %d linhas; texto %d arquivos, %d linhas", n["production"], lines["production"], n["text"], lines["text"])
	if n["production"] > prodFiles || lines["production"] > maxLines || n["text"] > textFiles || lines["text"] > maxLines {
		size += fmt.Sprintf("; acima do limite (produção %d arquivos e %d linhas, texto %d e %d)", prodFiles, maxLines, textFiles, maxLines)
	} else {
		size += "; dentro do limite"
	}
	seen := map[string]bool{}
	hit := func(v, why string) {
		if s := v + " (" + why + ")"; !seen[s] {
			seen[s] = true
			vetoes = append(vetoes, s)
		}
	}
	for _, f := range files {
		for _, pv := range pathVetoes {
			if pv.re.MatchString(f.path) {
				hit(pv.veto, "caminho "+f.path)
			}
		}
	}
	for _, a := range added {
		for _, wv := range wordVetoes {
			if m := wv.re.FindString(a.line); m != "" {
				hit(wv.veto, fmt.Sprintf("%q em %s", m, a.path))
			}
		}
	}
	return
}

// ---- project.yaml, V5 and the gate ----

type gateCmd struct{ key, value string }

var gateKeys = map[string]bool{"test": true, "lint": true, "typecheck": true, "build": true, "validate": true, "validate_sources": true}

// yamlScalar takes one pair of equal outer quotes off a value, never inner quotes; an unquoted value loses a trailing ` # comment`.
func yamlScalar(s string) string {
	s = strings.TrimSpace(s)
	if s != "" && (s[0] == '"' || s[0] == '\'') {
		if j := strings.LastIndexByte(s, s[0]); j > 0 {
			return s[1:j]
		}
		return s
	}
	if i := strings.Index(s, " #"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	return s
}

// readProject takes review_guide and the gate commands (null skipped) of a project.yaml; a missing file is empty, not an error.
func readProject(path string) (guide string, gates []gateCmd) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	inCommands, key := false, ""
	for _, l := range strings.Split(string(data), "\n") {
		l = strings.TrimRight(l, "\r")
		switch {
		case strings.HasPrefix(l, "review_guide:"):
			guide = yamlScalar(strings.TrimPrefix(l, "review_guide:"))
		case l != "" && l[0] != ' ' && l[0] != '#':
			inCommands = strings.HasPrefix(l, "commands:")
		case inCommands && strings.HasPrefix(l, "    value:") && key != "":
			if v := yamlScalar(strings.TrimPrefix(l, "    value:")); v != "" && v != "null" && gateKeys[key] {
				gates = append(gates, gateCmd{key, v})
			}
		case inCommands && len(l) > 2 && l[0] == ' ' && l[1] == ' ' && l[2] != ' ' && l[2] != '#':
			key = strings.TrimSuffix(strings.TrimSpace(strings.SplitN(l, ":", 2)[0]), ":")
		}
	}
	return
}

// globRe turns a .gitignore-style glob into a regexp: `**` crosses folders, `*` and `?` do not, a pattern with no `/` matches any
// folder level, and a trailing `/` is the folder and everything below it.
func globRe(g string) *regexp.Regexp {
	anchored := strings.HasPrefix(g, "/") || strings.Contains(strings.TrimSuffix(g, "/"), "/")
	g = strings.TrimPrefix(g, "/")
	var b strings.Builder
	b.WriteString("^")
	if !anchored {
		b.WriteString("(?:.*/)?")
	}
	for i := 0; i < len(g); i++ {
		switch c := g[i]; {
		case c == '*' && i+1 < len(g) && g[i+1] == '*':
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	if strings.HasSuffix(g, "/") {
		b.WriteString(".*")
	} else {
		b.WriteString("(?:/.*)?")
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

var criticalGlob = regexp.MustCompile("^\\s*[-*]\\s+`([^`]+)`")

// criticalPaths is "caminho crítico tocado" for files, with the guide read from base (`git show <base>:<guide>`), never from the tree.
func criticalPaths(guide, base string, files []fileSig) string {
	if guide == "" {
		return "não verificado (project.yaml sem review_guide)"
	}
	g := filepath.ToSlash(filepath.Clean(guide))
	if filepath.IsAbs(guide) || strings.HasPrefix(g, "..") || strings.Contains(g, "/../") {
		return "não verificado (review_guide fora do repositório)"
	}
	text, err := gitOut("show", base+":"+g)
	if err != nil {
		return "não verificado (guia ilegível na base)"
	}
	in := false
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "## ") {
			in = strings.HasPrefix(l, "## Caminhos críticos")
		} else if m := criticalGlob.FindStringSubmatch(l); in && m != nil {
			re := globRe(strings.SplitN(m[1], " ", 2)[0])
			for _, f := range files {
				if re.MatchString(f.path) {
					return "sim (" + m[1] + ")"
				}
			}
		}
	}
	return "não"
}

func runGate(cmdline string) (int, string) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", cmdline)
	} else {
		cmd = exec.Command("sh", "-c", cmdline)
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	tail := lines[len(lines)-1]
	if err == nil {
		return 0, tail
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), tail
	}
	return -1, err.Error()
}

func triagemDepois(dir, pr string, stdout io.Writer) error {
	base, closed := "", false
	_, r, _, err := triagemWorld()
	if err != nil {
		return err
	}
	var sum string
	if pr != "" {
		if !refOK.MatchString(pr) {
			return triagemError("--pr: referência inválida " + pr)
		}
		base = pr
	} else {
		if sum, _, _, err = blindpack.Close(".", dir); err != nil {
			return err
		}
		closed = true
		if base, err = packBase(dir); err != nil {
			return err
		}
	}
	files, added, err := readDiff(base, pr != "")
	if err != nil {
		return err
	}
	var guide string
	var gates []gateCmd
	if r.Dir != "" {
		guide, gates = readProject(filepath.Join(r.Dir, "project.yaml"))
	}
	total := 0
	for _, f := range files {
		total += f.lines
	}
	size, vetoes := sizeAndVetoes(files, added)
	if len(vetoes) == 0 {
		vetoes = []string{"nenhum"}
	}
	if closed {
		fmt.Fprintf(stdout, "pacote: %s\nmanifest: %s\n", dir, sum)
	}
	fmt.Fprintf(stdout, "base: %s\narquivos: %d, linhas: %d\ntamanho: %s\nvetos: %s\ncaminho crítico tocado: %s\n", base, len(files), total, size, strings.Join(vetoes, "; "), criticalPaths(guide, base, files))
	switch {
	case pr != "":
		fmt.Fprintln(stdout, "gate: não rodado (--pr)")
	case len(gates) == 0:
		fmt.Fprintln(stdout, "gate: nenhum comando no project.yaml")
	default:
		fmt.Fprintln(stdout, "gate:")
		for _, g := range gates {
			code, tail := runGate(g.value)
			fmt.Fprintf(stdout, "  %s: %s -> saída %d", g.key, g.value, code)
			if code != 0 {
				fmt.Fprintf(stdout, " (%s)", tail)
			}
			fmt.Fprintln(stdout)
		}
	}
	return nil
}
