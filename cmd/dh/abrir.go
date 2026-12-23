package main

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"

	"github.com/danielmalka/dev-harness/internal/harness"
)

//go:embed perfis/*.md
var perfisDoKit embed.FS

// clisAbrir is the closed list of CLIs with the argv that precedes the initial prompt. None is a permission or non-interactive flag (PRD-041 R1, R4).
var clisAbrir = map[string][]string{
	"agy":      {"-i"},
	"claude":   nil,
	"codex":    nil,
	"mcode":    nil,
	"opencode": {"--prompt"},
}

const usoAbrir = "abrir <cli> <perfil> [instrução] [--worktree <nome>] [--model <nome>]"

// executarAbrir runs the built command in dir on this terminal and returns its exit code. A variable so tests create no process.
var executarAbrir = func(dir, nome string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	cmd := exec.Command(nome, args...)
	cmd.Dir = dir // also sets PWD, which some CLIs read instead of the process cwd
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	// Ctrl-C reaches the whole foreground group: the CLI handles it and dh must outlive it.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if code := exit.ExitCode(); code >= 0 {
			return code, nil
		}
		return 1, nil // killed by a signal
	}
	return 0, err
}

// comandoAbrirCLI builds the argv; nothing here ever goes through a shell.
func comandoAbrirCLI(cli, binario, modelo, prompt, cwd string, dentroDoTmux bool) (string, []string) {
	var args []string
	if modelo != "" {
		args = []string{"--model", modelo}
	}
	args = append(append(args, clisAbrir[cli]...), prompt)
	if !dentroDoTmux {
		return binario, args
	}
	// tmux expands formats in -c, and reads an argument ending in ";" as a command separator.
	tmuxArgs := append([]string{"new-window", "-c", strings.ReplaceAll(cwd, "#", "##"), "--", binario}, args...)
	for i, a := range tmuxArgs {
		if rest, ok := strings.CutSuffix(a, ";"); ok {
			tmuxArgs[i] = rest + `\;`
		}
	}
	return "tmux", tmuxArgs
}

func pastaPerfis() string {
	if home := harness.Home(); home != "" {
		return filepath.Join(home, "perfis")
	}
	return ""
}

// lerPerfil returns the owner's <home>/perfis/<nome>.md, else the kit's; fs.ErrNotExist when neither has it.
func lerPerfil(nome string) (string, error) {
	if nome == "" || strings.ContainsAny(nome, `/\`) || strings.Contains(nome, "..") {
		return "", fs.ErrNotExist
	}
	if pasta := pastaPerfis(); pasta != "" {
		data, err := os.ReadFile(filepath.Join(pasta, nome+".md"))
		if !errors.Is(err, fs.ErrNotExist) {
			return string(data), err
		}
	}
	data, err := perfisDoKit.ReadFile("perfis/" + nome + ".md")
	return string(data), err
}

func perfisValidos() []string {
	var nomes []string
	add := func(entries []fs.DirEntry) {
		for _, e := range entries {
			if nome, ok := strings.CutSuffix(e.Name(), ".md"); ok && !e.IsDir() {
				nomes = append(nomes, nome)
			}
		}
	}
	doKit, _ := perfisDoKit.ReadDir("perfis")
	add(doKit)
	if pasta := pastaPerfis(); pasta != "" {
		doDono, _ := os.ReadDir(pasta) // missing folder: only the kit profiles
		add(doDono)
	}
	slices.Sort(nomes)
	return slices.Compact(nomes)
}

func runAbrir(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	falhar := func(format string, a ...any) int {
		printError(stderr, fmt.Sprintf(format, a...))
		return 1
	}
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		fmt.Fprintln(stdout, "uso: dh "+usoAbrir)
		return 0
	}
	recusar := func(format string, a ...any) int {
		code := falhar(format, a...)
		fmt.Fprintln(stderr, "uso: dh "+usoAbrir)
		return code
	}
	var posicionais []string
	opcoes := map[string]string{}
	for i := 0; i < len(args); i++ {
		if !strings.HasPrefix(args[i], "-") {
			posicionais = append(posicionais, args[i])
			continue
		}
		nome, valor, junto := strings.Cut(args[i], "=")
		if nome != "--worktree" && nome != "--model" {
			return recusar("opção desconhecida: %s", args[i])
		}
		if !junto && i+1 < len(args) {
			i++
			valor = args[i]
		}
		if valor == "" || strings.HasPrefix(valor, "-") {
			return recusar("%s exige um valor", nome)
		}
		if _, ja := opcoes[nome]; ja {
			return recusar("opção repetida: %s", nome)
		}
		opcoes[nome] = valor
	}
	args = posicionais
	worktree, modelo := opcoes["--worktree"], opcoes["--model"]
	if len(args) < 2 || len(args) > 3 {
		return falhar("uso: dh %s", usoAbrir)
	}
	cli, perfil := args[0], args[1]
	if _, ok := clisAbrir[cli]; !ok {
		nomes := make([]string, 0, len(clisAbrir))
		for nome := range clisAbrir {
			nomes = append(nomes, nome)
		}
		slices.Sort(nomes)
		return falhar("CLI desconhecida: %s (válidas: %s)", cli, strings.Join(nomes, ", "))
	}
	// The interactive `opencode` takes no --model (only `opencode mini` does).
	if modelo != "" && cli == "opencode" {
		return falhar("a CLI %s não tem flag de modelo: abra sem --model e escolha o modelo dentro dela", cli)
	}
	prompt, err := lerPerfil(perfil)
	if errors.Is(err, fs.ErrNotExist) {
		return falhar("perfil desconhecido: %s (válidos: %s)", perfil, strings.Join(perfisValidos(), ", "))
	}
	if err != nil {
		return falhar("não foi possível ler o perfil %s: %v", perfil, err)
	}
	prompt = strings.TrimRight(prompt, "\r\n")
	if len(args) == 3 && args[2] != "" {
		prompt += "\n\n" + args[2]
	}
	if strings.HasPrefix(prompt, "-") {
		prompt = "\n" + prompt // never read as a flag
	}
	binario, err := exec.LookPath(cli)
	if err != nil {
		return falhar("a CLI %s não está instalada (não encontrada no PATH)", cli)
	}
	// A batch shim runs through cmd.exe, which would parse the instruction and cut it at the first line break.
	if ext := strings.ToLower(filepath.Ext(binario)); ext == ".cmd" || ext == ".bat" {
		return falhar("a CLI %s é um script %s (%s): o dh abrir só executa binários, para a instrução não passar pelo shell", cli, ext, binario)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return falhar("não foi possível ler a pasta atual: %v", err)
	}
	if worktree != "" {
		if cwd, err = pastaWorktree(worktree, stdin, stderr); err != nil {
			return falhar("%v", err)
		}
	}
	nome, argv := comandoAbrirCLI(cli, binario, modelo, prompt, cwd, os.Getenv("TMUX") != "")
	code, err := executarAbrir(cwd, nome, argv, stdin, stdout, stderr)
	if err != nil {
		return falhar("não foi possível abrir %s: %v", cli, err)
	}
	return code
}
