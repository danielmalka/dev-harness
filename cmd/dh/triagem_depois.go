package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/danielmalka/dev-harness/internal/blindpack"
)

// depoisArgs are the options of `dh triagem depois`: with neither pr nor sinais it works on a pack dir; --pr reads base...HEAD
// (the PR, item 9 of the coordinator) and --sinais the tree against base, both read-only (no pack, no gate; the mod uses --sinais).
type depoisArgs struct{ dir, pr, sinais, id string }

func triagemDepois(a depoisArgs, stdout io.Writer) error {
	_, r, triage, err := triagemWorld()
	if err != nil {
		return err
	}
	readOnly := a.pr != "" || a.sinais != ""
	base, mode := a.pr+a.sinais, "--pr"
	if a.sinais != "" {
		mode = "--sinais"
	}
	if readOnly {
		if !refOK.MatchString(base) {
			return triagemError(mode + ": referência inválida " + base)
		}
	} else {
		// A stale verdict of an earlier pass never survives: it is removed first (this also proves dir is a pack).
		if err = blindpack.SetVerdict(a.dir, nil); err != nil {
			return err
		}
		if base, err = packBase(a.dir); err != nil {
			return err
		}
	}
	var guide string
	var gates []gateCmd
	var off bool
	if r.Dir != "" {
		guide, gates, off = readProject(filepath.Join(r.Dir, "project.yaml"))
	}
	codes, gateOut := map[string]int{}, &strings.Builder{}
	switch {
	case readOnly:
		fmt.Fprintf(gateOut, "gate: não rodado (%s)\n", mode)
	case len(gates) == 0:
		fmt.Fprintln(gateOut, "gate: nenhum comando no project.yaml")
	default:
		fmt.Fprintln(gateOut, "gate:")
		for _, g := range gates {
			code, tail := runGate(runtime.GOOS, g.value)
			codes[g.key] = code
			fmt.Fprintf(gateOut, "  %s: %s -> saída %d", g.key, g.value, code)
			if code != 0 {
				fmt.Fprintf(gateOut, " (%s)", tail)
			}
			fmt.Fprintln(gateOut)
		}
	}
	files, added, err := readDiff(base, a.pr != "")
	if err != nil {
		return err
	}
	total := 0
	for _, f := range files {
		total += f.lines
	}
	size, vetoes := sizeAndVetoes(files, added)
	critical := "não verificado (sem harness dir)"
	if r.Dir != "" {
		critical = criticalPaths(guide, base, files)
	}
	shown := vetoes
	if len(shown) == 0 {
		shown = []string{"nenhum"}
	}
	var head, tail string
	if !readOnly {
		in := provaInput{id: a.id, hasHarness: r.Dir != "" && triage != "", triageOff: off, gates: map[string]string{}, codes: codes, files: files, size: size, vetoes: vetoes, critical: critical, guide: guide}
		for _, g := range gates {
			in.gates[g.key] = g.value
		}
		if data, err := os.ReadFile(filepath.Join(a.dir, "criterio.md")); err == nil {
			in.criterio, in.hasCriterio = data, true
		}
		if row := initialRow(triage, a.id); row != nil {
			in.hasRow, in.triageRowLevel, in.triageRowForced = true, row[2], row[6]
		}
		keys, why := provaReasons(in)
		if len(why) == 0 {
			if err := blindpack.SetVerdict(a.dir, verdictText(a.id, base, keys, codes)); err != nil {
				return err
			}
			tail = "dispensa do qa-verifier: sim (selo provado; veredito no pacote)\n"
		} else {
			tail = "dispensa do qa-verifier: não (" + strings.Join(why, "; ") + "); despache 1 qa-verifier cego\n"
		}
		sum, _, _, err := blindpack.Close(".", a.dir)
		if err != nil {
			return err
		}
		head = fmt.Sprintf("pacote: %s\nmanifest: %s\n", a.dir, sum)
	}
	fmt.Fprintf(stdout, "%sbase: %s\narquivos: %d, linhas: %d\ntamanho: %s\nvetos: %s\ncaminho crítico tocado: %s\n%s%s", head, base, len(files), total, size, strings.Join(shown, "; "), critical, gateOut.String(), tail)
	return nil
}
