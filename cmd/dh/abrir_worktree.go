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
	"slices"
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
	worktrees, err := worktreesDoGit()
	if err != nil {
		return "", err
	}
	if fi, err := os.Stat(pasta); err == nil && fi.IsDir() {
		if !listada(worktrees, fi) {
			return "", fmt.Errorf("a pasta .worktrees/%s existe, mas o git não a lista como worktree; nada foi aberto", nome)
		}
		return pasta, nil
	}
	var nomes []string
	entradas, _ := os.ReadDir(filepath.Dir(pasta)) // missing folder: none yet
	for _, e := range entradas {
		// Stat, not e.Info: a symlink to a worktree opens, so it is listed too.
		if fi, err := os.Stat(filepath.Join(filepath.Dir(pasta), e.Name())); err == nil && fi.IsDir() && listada(worktrees, fi) {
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
	origem, err := origemDoHead()
	if err != nil {
		return "", err
	}
	fmt.Fprintf(stderr, "Worktrees existentes: %s\nCriar .worktrees/%s (branch nova %s, a partir %s)? [s/N] ", existentes, nome, nome, origem)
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

// worktreesDoGit returns the folders git lists as worktrees, without the stale ones it would prune.
func worktreesDoGit() ([]os.FileInfo, error) {
	out, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil, fmt.Errorf("o git não listou as worktrees: %w", err)
	}
	var infos []os.FileInfo
	for _, bloco := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n\n") {
		linha, resto, _ := strings.Cut(bloco, "\n")
		pasta, ok := strings.CutPrefix(linha, "worktree ")
		if !ok || strings.HasPrefix(resto, "prunable") || strings.Contains(resto, "\nprunable") {
			continue
		}
		if fi, err := os.Stat(pasta); err == nil {
			infos = append(infos, fi)
		}
	}
	return infos, nil
}

func listada(worktrees []os.FileInfo, pasta os.FileInfo) bool {
	return slices.ContainsFunc(worktrees, func(w os.FileInfo) bool { return os.SameFile(w, pasta) })
}

// origemDoHead names what a new branch starts from: the current branch, or the commit when HEAD is detached.
func origemDoHead() (string, error) {
	if out, err := exec.Command("git", "symbolic-ref", "--quiet", "--short", "HEAD").Output(); err == nil {
		return "da branch " + strings.TrimSpace(string(out)), nil
	}
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("o git não informou o HEAD atual: %w", err)
	}
	return "do commit " + strings.TrimSpace(string(out)), nil
}
