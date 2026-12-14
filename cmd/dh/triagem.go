package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/danielmalka/dev-harness/internal/blindpack"
	"github.com/danielmalka/dev-harness/internal/harness"
)

const triagemUsage = "uso: dh triagem antes --id <tarefa> --base <ref> [--criterio <arquivo>] (--pedido-arquivo <arquivo>... | --pedido-stdin) | dh triagem depois <dir> [--pr <base>] | dh triagem fim <dir> --nivel-final <nível> --resultado <valor> [--subida <texto>]"

// runTriagem is `dh triagem` (PRD-037 C, experimental, ADR-017): the three calls of the simples short path. It reuses the blind
// pack (`pacote-cego`) and the metrics folder of `harness-path`; the TRIAGE.md keeps the 12 columns of the skill `triage`.
func runTriagem(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printError(stderr, triagemUsage)
		return 1
	}
	pos, flags, ok := triagemArgs(args[1:])
	if !ok {
		printError(stderr, triagemUsage)
		return 1
	}
	var err error
	switch args[0] {
	case "antes":
		if len(pos) == 0 && len(flags["--id"]) == 1 && len(flags["--base"]) == 1 && len(flags["--criterio"]) <= 1 {
			err = triagemAntes(flags, stdin, stdout)
			break
		}
		err = errUsage
	case "depois":
		if len(pos) == 1 && len(flags["--pr"]) <= 1 && len(flags) == len(flags["--pr"]) {
			err = triagemDepois(pos[0], first(flags["--pr"]), stdout)
			break
		}
		err = errUsage
	case "fim":
		if len(pos) == 1 && len(flags["--nivel-final"]) == 1 && len(flags["--resultado"]) == 1 && len(flags["--subida"]) <= 1 {
			err = triagemFim(pos[0], flags, stdout)
			break
		}
		err = errUsage
	default:
		err = errUsage
	}
	if err != nil {
		if err == errUsage {
			printError(stderr, triagemUsage)
		} else {
			printError(stderr, err.Error())
		}
		return 1
	}
	return 0
}

type triagemError string

func (e triagemError) Error() string { return string(e) }

const errUsage = triagemError("uso")

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}

// triagemArgs splits positionals from the known flags; --pedido-stdin takes no value, the others take one.
func triagemArgs(args []string) (pos []string, flags map[string][]string, ok bool) {
	flags = map[string][]string{}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--pedido-stdin":
			if flags[a] != nil {
				return nil, nil, false
			}
			flags[a] = []string{}
		case "--id", "--base", "--criterio", "--pedido-arquivo", "--pr", "--nivel-final", "--resultado", "--subida":
			if i+1 == len(args) {
				return nil, nil, false
			}
			i++
			flags[a] = append(flags[a], args[i])
		default:
			if len(a) > 1 && a[0] == '-' {
				return nil, nil, false
			}
			pos = append(pos, a)
		}
	}
	return pos, flags, true
}

// ---- TRIAGE.md ----

const triageHeader = "| data | id da tarefa | nível proposto | nível final | motivo ou veto | sinais | forçado pelo dono | subida pós-diff | resultado do verificador | modelo da sessão | hash do brief | reaberto |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n"

func cell(s string) string {
	s = strings.TrimSpace(strings.NewReplacer("|", "/", "\r", " ", "\n", " ").Replace(s))
	if s == "" {
		return "—"
	}
	return s
}

func appendTriageRow(path string, cells []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(old)
	if text == "" {
		text = triageHeader
	} else if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	for i := range cells {
		cells[i] = cell(cells[i])
	}
	return os.WriteFile(path, []byte(text+"| "+strings.Join(cells, " | ")+" |\n"), 0o644)
}

// lastTriageRow is the 12 cells of the last table row, or nil.
func lastTriageRow(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var last []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "|") && !strings.HasPrefix(l, "|---") && !strings.HasPrefix(l, "| data ") {
			c := strings.Split(strings.Trim(l, "|"), "|")
			for i := range c {
				c[i] = strings.TrimSpace(c[i])
			}
			if len(c) == 12 {
				last = c
			}
		}
	}
	return last
}

// triagemWorld resolves the repo, its harness dir and its TRIAGE.md ("" when there is no metrics folder).
func triagemWorld() (repo string, r harness.Resolved, triage string, err error) {
	if repo, err = filepath.Abs("."); err != nil {
		return
	}
	home, err := harness.EnsureHome()
	if err != nil {
		return
	}
	c, err := harness.LoadConfig(home)
	if err != nil {
		return
	}
	r = harness.Resolve(repo, c)
	if m, _, _ := metricsFor(repo, home, c); m != "" {
		triage = filepath.Join(m, "TRIAGE.md")
	}
	return
}

var shaLine = regexp.MustCompile(`(?m)^sha: ([0-9a-f]{40,64})$`)

func packBase(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "base.txt"))
	if err != nil {
		return "", err
	}
	m := shaLine.FindSubmatch(data)
	if m == nil {
		return "", triagemError("base.txt sem a linha sha")
	}
	return string(m[1]), nil
}

// ---- antes ----

func triagemAntes(flags map[string][]string, stdin io.Reader, stdout io.Writer) error {
	id := flags["--id"][0]
	if strings.TrimSpace(id) == "" || strings.ContainsAny(id, "|\r\n") {
		return triagemError("--id inválido: vazio, ou com | ou quebra de linha")
	}
	_, r, triage, err := triagemWorld()
	if err != nil {
		return err
	}
	var dirOut, errOut bytes.Buffer
	start := map[string][]string{"--base": flags["--base"], "--criterio": flags["--criterio"], "--pedido-arquivo": flags["--pedido-arquivo"], "--pedido-stdin": flags["--pedido-stdin"]}
	for k, v := range start {
		if v == nil {
			delete(start, k)
		}
	}
	if pcStart(nil, start, stdin, &dirOut, &errOut) != 0 {
		return triagemError(strings.TrimSpace(errOut.String()))
	}
	dir := strings.TrimSpace(dirOut.String())
	sha, err := packBase(dir)
	if err != nil {
		return err
	}
	note := "não gravado (sem pasta metrics)"
	if triage != "" {
		row := []string{time.Now().UTC().Format("2006-01-02T15:04:05Z"), id, "simples", "—", "caminho curto (dh triagem antes)", "—", "não", "—", "—", "—", "—", "—"}
		if err := appendTriageRow(triage, row); err != nil {
			return err
		}
		note = triage + " (linha inicial gravada)"
	}
	harnessDir := r.Dir
	if harnessDir == "" {
		harnessDir = "none"
	}
	fmt.Fprintf(stdout, "harness: %s\nmetrics: %s\nbase: %s\npacote: %s\ntriage: %s\n", harnessDir, filepath.Dir(triage), sha, dir, note)
	return nil
}

// ---- depois ----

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

func yamlScalar(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, " #"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	return strings.Trim(s, `"'`)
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

// ---- fim ----

func triagemFim(dir string, flags map[string][]string, stdout io.Writer) error {
	level := strings.ToLower(strings.TrimSpace(flags["--nivel-final"][0]))
	switch level {
	case "investigacao", "investigação":
		level = "investigação"
	case "perguntar", "simples", "completo":
	default:
		return triagemError("--nivel-final deve ser investigação, perguntar, simples ou completo")
	}
	result := strings.TrimSpace(flags["--resultado"][0])
	if result == "" {
		return triagemError("--resultado vazio")
	}
	rise := "—"
	if s := strings.TrimSpace(first(flags["--subida"])); s != "" {
		rise = s
	}
	_, _, triage, err := triagemWorld()
	if err != nil {
		return err
	}
	base, err := packBase(dir)
	if err != nil {
		return err
	}
	note := "não gravado (sem pasta metrics)"
	if prev := lastTriageRow(triage); triage != "" && prev != nil {
		files, _, err := readDiff(base, false)
		if err != nil {
			return err
		}
		total := 0
		for _, f := range files {
			total += f.lines
		}
		hash := "—"
		if m, err := os.ReadFile(filepath.Join(dir, "MANIFEST.sha256")); err == nil {
			s := sha256.Sum256(m)
			hash = hex.EncodeToString(s[:])
		}
		row := []string{time.Now().UTC().Format("2006-01-02T15:04:05Z"), prev[1], prev[2], level, prev[4], fmt.Sprintf("%d arquivos, %d linhas", len(files), total), prev[6], rise, result, prev[9], hash, "—"}
		if err := appendTriageRow(triage, row); err != nil {
			return err
		}
		note = triage + " (linha final gravada)"
	} else if triage != "" {
		return triagemError("TRIAGE.md sem a linha inicial: rode `dh triagem antes` primeiro")
	}
	n, err := blindpack.Clean(".", dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "triage: %s\nremovidos %d\n", note, n)
	return nil
}
