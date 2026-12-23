package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/danielmalka/dev-harness/internal/harness"
)

var nomeWorktree = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// terminalInterativo reports whether the owner can answer a question on stdin. A variable so tests can answer.
var terminalInterativo = func(stdin io.Reader) bool {
	f, ok := stdin.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull) // also a character device
	return err != nil || !os.SameFile(fi, null)
}

// pastaWorktree returns <main checkout>/.worktrees/<nome>, creating it on a branch <nome> only after the owner's "s".
// It never removes a worktree (ADR-014).
func pastaWorktree(nome string, stdin io.Reader, stderr io.Writer) (string, error) {
	if !nomeWorktree.MatchString(nome) {
		return "", fmt.Errorf("nome de worktree inválido: %q (use letras, números, _ e -, começando por letra ou número)", nome)
	}
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", errors.New("--worktree exige uma pasta dentro de um repositório git")
	}
	raiz := filepath.FromSlash(strings.TrimRight(string(out), "\r\n"))
	if wt := harness.LinkedWorktree(raiz); wt != nil {
		raiz = wt.Main
	}
	pasta := filepath.Join(raiz, ".worktrees", nome)
	if fi, err := os.Stat(pasta); err == nil && fi.IsDir() {
		return pasta, nil
	}
	var nomes []string
	entradas, _ := os.ReadDir(filepath.Dir(pasta)) // missing folder: none yet
	for _, e := range entradas {
		if e.IsDir() {
			nomes = append(nomes, e.Name())
		}
	}
	existentes := "nenhuma"
	if len(nomes) > 0 {
		existentes = strings.Join(nomes, ", ")
	}
	if !terminalInterativo(stdin) {
		return "", fmt.Errorf("a worktree .worktrees/%s não existe (existentes: %s)", nome, existentes)
	}
	fmt.Fprintf(stderr, "Worktrees existentes: %s\nCriar .worktrees/%s? [s/N] ", existentes, nome)
	resposta, _ := bufio.NewReader(stdin).ReadString('\n') // EOF is a "no"
	if !strings.EqualFold(strings.TrimSpace(resposta), "s") {
		return "", errors.New("worktree não criada; nada foi aberto")
	}
	// HEAD is that of the current folder, which may itself be a worktree.
	if out, err := exec.Command("git", "worktree", "add", "-b", nome, pasta, "HEAD").CombinedOutput(); err != nil {
		return "", fmt.Errorf("o git não criou a worktree: %s", strings.TrimSpace(string(out)))
	}
	return pasta, nil
}
