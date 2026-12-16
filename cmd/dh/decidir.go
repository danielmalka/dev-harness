package main

import (
	"fmt"
	"io"
	"os"

	"github.com/danielmalka/dev-harness/internal/decidir"
)

const decidirUsage = "uso: dh decidir --validar <perguntas.json> [<respostas.json>]"

// runDecidir is `dh decidir` (PRD-038 A, experimental, ADR-017): for now only `--validar`, which checks a questions file
// and, when given, an answers file against it. Prints `ok` on success; each violation goes to stderr and exits 1.
func runDecidir(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) < 2 || len(args) > 3 || args[0] != "--validar" {
		printError(stderr, decidirUsage)
		return 1
	}
	perguntas, err := readLimited(args[1])
	if err != nil {
		printError(stderr, err.Error())
		return 1
	}
	p, vs := decidir.ParsePerguntas(perguntas)
	if len(vs) == 0 && len(args) == 3 {
		respostas, err := readLimited(args[2])
		if err != nil {
			printError(stderr, err.Error())
			return 1
		}
		vs = decidir.ValidarRespostas(p, respostas)
	}
	if len(vs) > 0 {
		for _, v := range vs {
			printError(stderr, v.String())
		}
		return 1
	}
	fmt.Fprintln(stdout, "ok")
	return 0
}

// readLimited reads a file but never more than one byte past the schema limit, so a huge file is refused without loading it.
func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, decidir.MaxBytes+1))
}
