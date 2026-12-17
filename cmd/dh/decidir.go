package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/danielmalka/dev-harness/internal/decidir"
)

const decidirUsage = "uso: dh decidir [--validar] <perguntas.json> [<respostas.json>, só com --validar] [--espera <duração>]"

// Exit codes of `dh decidir` (PRD-038 R18); they do not change between minors.
const (
	decidirEnviou   = 0
	decidirErro     = 1
	decidirCancelou = 2
	decidirEsgotou  = 3
)

// runDecidir is `dh decidir` (PRD-038, experimental, ADR-017). With `--validar` it checks a questions file and, when
// given, an answers file against it; otherwise it serves the form and prints the validated answers (decidir_serve.go).
func runDecidir(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var pos []string
	var validar bool
	var espera time.Duration
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--validar":
			validar = true
		case a == "--espera" && i+1 < len(args):
			i++
			d, err := time.ParseDuration(args[i])
			if err != nil || d <= 0 {
				printError(stderr, "--espera pede uma duração positiva, como 30m")
				return decidirErro
			}
			espera = d
		case strings.HasPrefix(a, "--"):
			printError(stderr, decidirUsage)
			return decidirErro
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 || validar && (len(pos) > 2 || espera > 0) || !validar && len(pos) > 1 {
		printError(stderr, decidirUsage)
		return decidirErro
	}
	perguntas, err := readLimited(pos[0])
	if err != nil {
		printError(stderr, err.Error())
		return decidirErro
	}
	p, vs := decidir.ParsePerguntas(perguntas)
	if len(vs) == 0 && len(pos) == 2 {
		respostas, err := readLimited(pos[1])
		if err != nil {
			printError(stderr, err.Error())
			return decidirErro
		}
		vs = decidir.ValidarRespostas(p, respostas)
	}
	if len(vs) > 0 {
		for _, v := range vs {
			printError(stderr, v.String())
		}
		return decidirErro
	}
	if !validar {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return servirDecidir(ctx, p, espera, stdout, stderr)
	}
	fmt.Fprintln(stdout, "ok")
	return decidirEnviou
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
