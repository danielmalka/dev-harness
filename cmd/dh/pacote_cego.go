package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/danielmalka/dev-harness/internal/blindpack"
	"github.com/danielmalka/dev-harness/internal/build"
)

const pcUsage = "uso: dh pacote-cego iniciar --base <ref> (--pedido-arquivo <arquivo>... | --pedido-stdin) [--criterio <arquivo>] [--pasta <dir>] | dh pacote-cego fechar <dir> | dh pacote-cego diff <base> | dh pacote-cego conferir <dir> --manifest <sha256> | dh pacote-cego limpar <dir> | dh pacote-cego guardar-pedido --pasta <dir> | dh pacote-cego limpar-sessao <dir>"

// runPacoteCego is the portable layer of the blind review pack (card 440): it works in any runtime with a shell and git,
// with or without the Claude Code mod. Every subcommand runs in the current repo and exits 1 on any error; for conferir a
// non-zero exit means the checker returns blocked, never a verdict.
func runPacoteCego(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printError(stderr, pcUsage)
		return 1
	}
	pos, flags, ok := pcArgs(args[1:])
	if !ok {
		printError(stderr, pcUsage)
		return 1
	}
	if args[0] == "guardar-pedido" {
		// no positional, exactly one --pasta; the prompt comes on stdin.
		if len(pos) != 0 || len(flags["--pasta"]) != 1 || len(flags) != 1 {
			printError(stderr, pcUsage)
			return 1
		}
	} else if args[0] != "iniciar" {
		// fechar, diff, limpar and limpar-sessao take one positional and no flag; conferir also takes exactly one --manifest.
		manifest := len(flags["--manifest"]) == 1 && len(flags) == 1
		if len(pos) != 1 || (args[0] == "conferir") != manifest || (args[0] != "conferir" && len(flags) != 0) {
			printError(stderr, pcUsage)
			return 1
		}
	}
	fail := func(prefix string, err error) int {
		printError(stderr, prefix+err.Error())
		return 1
	}
	switch args[0] {
	case "iniciar":
		return pcStart(pos, flags, stdin, stdout, stderr)
	case "fechar":
		dir := pos[0]
		sum, files, lines, err := blindpack.Close(".", dir)
		if err != nil {
			return fail("", err)
		}
		fmt.Fprintf(stdout, "%s\nsinais: %d arquivos, %d linhas\n", sum, files, lines)
		return 0
	case "diff":
		base := pos[0]
		patch, err := blindpack.Diff(".", base)
		if err != nil {
			return fail("", err)
		}
		stdout.Write(patch)
		return 0
	case "conferir":
		dir := pos[0]
		origin, err := blindpack.Check(".", dir, flags["--manifest"][0])
		if err != nil {
			return fail("não confere: ", err)
		}
		fmt.Fprintf(stdout, "confere\norigem: %s\ndh: %s sha256:%s\n", origin, build.Version, selfSHA())
		return 0
	case "limpar":
		dir := pos[0]
		n, err := blindpack.Clean(".", dir)
		if err != nil {
			return fail("", err)
		}
		fmt.Fprintf(stdout, "removidos %d\n", n)
		return 0
	case "guardar-pedido":
		text, err := io.ReadAll(stdin)
		if err != nil {
			return fail("", err)
		}
		path, sum, err := blindpack.SaveRequest(".", flags["--pasta"][0], text)
		if err != nil {
			return fail("", err)
		}
		fmt.Fprintf(stdout, "%s\n%s\n", path, sum)
		return 0
	case "limpar-sessao":
		n, err := blindpack.CleanSession(pos[0], time.Now())
		if err != nil {
			return fail("", err)
		}
		fmt.Fprintf(stdout, "removidos %d\n", n)
		return 0
	}
	printError(stderr, pcUsage)
	return 1
}

func pcStart(pos []string, flags map[string][]string, stdin io.Reader, stdout, stderr io.Writer) int {
	files, useStdin := flags["--pedido-arquivo"], flags["--pedido-stdin"] != nil
	if len(pos) != 0 || len(flags["--base"]) != 1 || len(flags["--criterio"]) > 1 || len(flags["--pasta"]) > 1 || (len(files) > 0) == useStdin {
		printError(stderr, pcUsage)
		return 1
	}
	var parts [][]byte
	origin := blindpack.OriginMod
	if useStdin {
		data, err := io.ReadAll(stdin)
		if err != nil {
			printError(stderr, err.Error())
			return 1
		}
		parts, origin = [][]byte{data}, blindpack.OriginDeclared
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			printError(stderr, err.Error())
			return 1
		}
		parts = append(parts, data)
	}
	var criterio []byte
	if c := flags["--criterio"]; len(c) == 1 {
		data, err := os.ReadFile(c[0])
		if err != nil {
			printError(stderr, err.Error())
			return 1
		}
		criterio = data
	}
	root := blindpack.DefaultRoot()
	if p := flags["--pasta"]; len(p) == 1 {
		root = p[0]
	}
	dir, err := blindpack.Start(".", root, flags["--base"][0], parts, origin, criterio, time.Now())
	if err != nil {
		printError(stderr, err.Error())
		return 1
	}
	fmt.Fprintln(stdout, dir)
	return 0
}

// pcArgs splits positionals from the known flags, in any order; --pedido-stdin takes no value, the others take one.
func pcArgs(args []string) (pos []string, flags map[string][]string, ok bool) {
	flags = map[string][]string{}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--pedido-stdin":
			if flags[a] != nil {
				return nil, nil, false
			}
			flags[a] = []string{}
		case "--base", "--pedido-arquivo", "--criterio", "--pasta", "--manifest":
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

// selfSHA identifies the exact dh binary that ran the check (a stale dh on the PATH once answered in place of the measured one).
func selfSHA() string {
	exe, err := os.Executable()
	if err != nil {
		return "desconhecido"
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return "desconhecido"
	}
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}
