package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/danielmalka/dev-harness/internal/decidir"
)

const decidirUsage = "uso: dh decidir [--validar] <perguntas.json> [<respostas.json>, só com --validar] [--espera <duração>] [--sem-navegador] [--respostas <arquivo|->] [--gravar]"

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
	var validar, semNavegador, gravar bool
	var respostasPath string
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
		case a == "--sem-navegador":
			semNavegador = true
		case a == "--gravar":
			gravar = true
		case a == "--respostas" && i+1 < len(args):
			i++
			if args[i] == "" {
				printError(stderr, decidirUsage)
				return decidirErro
			}
			respostasPath = args[i]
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
	if validar && (semNavegador || gravar || respostasPath != "") || respostasPath != "" && (semNavegador || espera > 0) {
		printError(stderr, decidirUsage)
		return decidirErro
	}
	// Fail before serving or reading --respostas when there is nowhere to save the copy (PRD-038 R29).
	var raiz string
	if gravar {
		var err error
		if raiz, err = gitRaiz(); err != nil {
			printError(stderr, "--gravar pede um repositório git na pasta atual: "+err.Error())
			return decidirErro
		}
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
	var guardar func([]byte) error
	if gravar {
		guardar = func(conteudo []byte) error {
			caminho, err := decidir.Gravar(raiz, p.Tema, time.Now(), conteudo)
			if err == nil {
				fmt.Fprintln(stderr, "dh decidir: cópia gravada em "+caminho)
			}
			return err
		}
	}
	if respostasPath != "" {
		return imprimirRespostas(p, respostasPath, guardar, stdin, stdout, stderr)
	}
	if !validar {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return servirDecidir(ctx, p, espera, guardar, semNavegador, stdout, stderr)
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

// maxSaida caps the indented answers; a variable so a test can lower it.
var maxSaida = decidir.MaxBytes

// imprimirRespostas is `--respostas <arquivo|->`: no server; it validates the file (or stdin, with "-") as the answers to p and
// prints it indented, once, like the server does (PRD-038 R28), then saves the exact stdout when asked.
func imprimirRespostas(p decidir.Perguntas, path string, guardar func([]byte) error, stdin io.Reader, stdout, stderr io.Writer) int {
	var dados []byte
	var err error
	if path == "-" {
		dados, err = io.ReadAll(io.LimitReader(stdin, decidir.MaxBytes+1))
	} else {
		dados, err = readLimited(path)
	}
	if err != nil {
		printError(stderr, err.Error())
		return decidirErro
	}
	if vs := decidir.ValidarRespostas(p, dados); len(vs) > 0 {
		for _, v := range vs {
			printError(stderr, v.String())
		}
		return decidirErro
	}
	var ind bytes.Buffer
	if err := json.Indent(&ind, bytes.TrimSpace(dados), "", "  "); err != nil {
		printError(stderr, err.Error())
		return decidirErro
	}
	if ind.Len()+1 > maxSaida { // the final newline counts: the file read back by --validar is what is capped // same cap as the server: a later --validar reads this back and refuses a file above it
		printError(stderr, "o respostas.json indentado passa de 1 MiB")
		return decidirErro
	}
	ind.WriteByte('\n')
	if _, err := stdout.Write(ind.Bytes()); err != nil {
		printError(stderr, "não consegui escrever as respostas: "+err.Error())
		return decidirErro
	}
	if guardar != nil {
		if err := guardar(ind.Bytes()); err != nil {
			printError(stderr, "não consegui gravar a cópia: "+err.Error())
			return decidirErro
		}
	}
	return decidirEnviou
}

// gitRaiz returns the top level of the git repository of the current folder.
func gitRaiz() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse --show-toplevel falhou: %w", err)
	}
	return filepath.Clean(strings.TrimSpace(string(out))), nil
}
