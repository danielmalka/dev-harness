package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/danielmalka/dev-harness/internal/blindpack"
	"github.com/danielmalka/dev-harness/internal/harness"
)

const triagemUsage = "uso: dh triagem antes --id <tarefa> --base <ref> [--criterio <arquivo>] [--forcado <nível>] [--nivel <nível>] (--pedido-arquivo <arquivo>... | --pedido-stdin) | dh triagem depois (<dir> [--id <tarefa>] | [<dir>] --pr <base> | --sinais <base>) | dh triagem fim <dir> --id <tarefa> --nivel-final <nível> --resultado <valor> [--subida <texto>]"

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
		if len(pos) == 0 && len(flags["--id"]) == 1 && len(flags["--base"]) == 1 && len(flags["--criterio"]) <= 1 && len(flags["--forcado"]) <= 1 && len(flags["--nivel"]) <= 1 {
			err = triagemAntes(flags, stdin, stdout)
			break
		}
		err = errUsage
	case "depois":
		pr, sinais, id := flags["--pr"], flags["--sinais"], flags["--id"]
		switch {
		case len(pr) > 1 || len(sinais) > 1 || len(id) > 1 || len(flags) != min(len(pr), 1)+min(len(sinais), 1)+min(len(id), 1):
			err = errUsage
		case len(pr)+len(sinais) == 0 && len(pos) == 1: // the pack: --id lets the dispensation read the task row
			err = triagemDepois(depoisArgs{dir: pos[0], id: first(id)}, stdout)
		case len(pr)+len(sinais) == 1 && len(pos) <= 1 && len(id) == 0: // read-only: no pack, no gate
			err = triagemDepois(depoisArgs{pr: first(pr), sinais: first(sinais)}, stdout)
		default:
			err = errUsage
		}
	case "fim":
		if len(pos) == 1 && len(flags["--id"]) == 1 && len(flags["--nivel-final"]) == 1 && len(flags["--resultado"]) == 1 && len(flags["--subida"]) <= 1 && len(flags["--nivel"]) == 0 {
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
		case "--id", "--base", "--criterio", "--forcado", "--nivel", "--pedido-arquivo", "--pr", "--sinais", "--nivel-final", "--resultado", "--subida":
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

// linkFile is os.Link, a variable so a test can make it fail for a reason other than "exists".
var linkFile = os.Link

// appendTriageRow adds one row with O_APPEND (the header first on an empty file), never rewriting what is there: two sessions
// writing the same TRIAGE.md do not lose each other's rows.
func appendTriageRow(path string, cells []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	for i := range cells {
		cells[i] = cell(cells[i])
	}
	line := "| " + strings.Join(cells, " | ") + " |\n"
	// A new file appears whole, header and row at once (temp file + link, which fails if the path exists), so two writers never both
	// see an empty file and both write the header; the loser appends.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".triage-*")
	if err != nil {
		return err
	}
	_, werr := tmp.WriteString(triageHeader + line)
	tmp.Close()
	defer os.Remove(tmp.Name())
	if werr != nil {
		return werr
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	err = linkFile(tmp.Name(), path)
	if err == nil {
		return nil
	}
	if !os.IsExist(err) {
		// Hard links can be unsupported (some filesystems, restricted sandboxes): O_EXCL still creates the file whole or fails if it exists.
		nf, cerr := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if cerr == nil {
			_, werr := nf.WriteString(triageHeader + line)
			if cerr = nf.Close(); werr != nil {
				return werr
			}
			return cerr
		}
		if !os.IsExist(cerr) {
			return cerr
		}
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	prefix := ""
	// The O_EXCL winner (fallback above) creates the file empty and writes after: wait for it before taking an empty file for a stale one.
	for i := 0; info.Size() == 0 && i < 100; i++ {
		time.Sleep(5 * time.Millisecond)
		if info, err = f.Stat(); err != nil {
			return err
		}
	}
	if info.Size() == 0 {
		prefix = triageHeader
	} else {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			prefix = "\n"
		}
	}
	if _, err := f.WriteString(prefix + line); err != nil {
		return err
	}
	return f.Close()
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

// level is the canonical name of a triage level, or "" when it is not one.
func level(s string) string {
	switch s = strings.ToLower(strings.TrimSpace(s)); s {
	case "investigacao", "investigação":
		return "investigação"
	case "perguntar", "simples", "completo":
		return s
	}
	return ""
}

// ---- antes ----

func triagemAntes(flags map[string][]string, stdin io.Reader, stdout io.Writer) error {
	id := flags["--id"][0]
	if strings.TrimSpace(id) == "" || strings.ContainsAny(id, "|\r\n") {
		return triagemError("--id inválido: vazio, ou com | ou quebra de linha")
	}
	proposed, forced := "simples", "não"
	if len(flags["--nivel"]) > 0 {
		if proposed = level(flags["--nivel"][0]); proposed == "" {
			return triagemError("--nivel deve ser investigação, perguntar, simples ou completo")
		}
	}
	if len(flags["--forcado"]) > 0 {
		f := flags["--forcado"][0]
		if proposed = level(f); proposed == "" {
			return triagemError("--forcado deve ser investigação, perguntar, simples ou completo")
		}
		forced = "sim (" + proposed + ")"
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
		row := []string{time.Now().UTC().Format("2006-01-02T15:04:05Z"), id, proposed, "—", "caminho curto (dh triagem antes)", "—", forced, "—", "—", "—", "—", "—"}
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

// ---- fim ----

// isNoRise is a --subida value that means the level did not rise: it is stored as "—", the only form the runner reads as none.
func isNoRise(s string) bool {
	switch strings.NewReplacer("ã", "a", "Ã", "a").Replace(strings.ToLower(strings.TrimSpace(s))) {
	case "", "—", "-", "nao", "nenhuma", "nenhum":
		return true
	}
	return false
}

// initialRow is the last row of the task id in TRIAGE.md (the one `antes` wrote), so a row of another task written in between is never read.
func initialRow(path, id string) []string {
	data, _ := os.ReadFile(path)
	var found []string
	for _, l := range strings.Split(string(data), "\n") {
		c := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|")
		if len(c) == 12 && strings.TrimSpace(c[1]) == id {
			for i := range c {
				c[i] = strings.TrimSpace(c[i])
			}
			found = c
		}
	}
	return found
}

func triagemFim(dir string, flags map[string][]string, stdout io.Writer) error {
	lvl := level(flags["--nivel-final"][0])
	if lvl == "" {
		return triagemError("--nivel-final deve ser investigação, perguntar, simples ou completo")
	}
	result := strings.TrimSpace(flags["--resultado"][0])
	if result == "" {
		return triagemError("--resultado vazio")
	}
	rise := "—"
	if s := first(flags["--subida"]); !isNoRise(s) {
		rise = strings.TrimSpace(s)
	}
	id := flags["--id"][0]
	_, _, triage, err := triagemWorld()
	if err != nil {
		return err
	}
	base, err := packBase(dir)
	if err != nil {
		return err
	}
	if provadoWord.MatchString(result) {
		// `provado` is the seal of the proof by command: only the bare word, never beside another result (never `provado` and
		// `verificado` for the same request), only for a simples the owner did not force, and only with the verdict `depois` sealed.
		prev := initialRow(triage, id)
		switch {
		case !strings.EqualFold(result, "provado"):
			return triagemError("--resultado: provado não se mistura com outro resultado")
		case lvl != "simples" || prev == nil || prev[6] != "não":
			return triagemError("provado só vale para um simples não forçado, com a linha da triagem de " + id)
		}
		if rise != "—" {
			return triagemError("provado não sobe de nível: --subida deve ficar vazia")
		}
		if err := checkProvado(dir, id, base); err != nil {
			return err
		}
		result = "provado"
	}
	note := "não gravado (sem pasta metrics)"
	if triage != "" {
		prev := initialRow(triage, id)
		if prev == nil {
			return triagemError("TRIAGE.md sem linha da tarefa " + id + ": rode `dh triagem antes` primeiro")
		}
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
		row := []string{time.Now().UTC().Format("2006-01-02T15:04:05Z"), id, prev[2], lvl, prev[4], fmt.Sprintf("%d arquivos, %d linhas", len(files), total), prev[6], rise, result, prev[9], hash, "—"}
		if err := appendTriageRow(triage, row); err != nil {
			return err
		}
		note = triage + " (linha final gravada)"
	}
	n, err := blindpack.Clean(".", dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "triage: %s\nremovidos %d\n", note, n)
	return nil
}
