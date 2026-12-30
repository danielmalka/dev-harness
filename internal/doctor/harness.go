package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/danielmalka/dev-harness/internal/harness"
)

// printHarness reports the resolved harness for the current directory (PRD-014 R14, R9, R6). It only warns: nothing here fails the diagnosis.
// Read-only: ~/.claude/settings.json is only ever read.
func printHarness(out io.Writer) {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(out, "harness: indisponível")
		return
	}
	var settings string
	if h, err := os.UserHomeDir(); err == nil {
		settings = filepath.Join(h, ".claude", "settings.json")
	}
	printHarnessFor(out, cwd, harness.Home(), settings)
}

func printHarnessFor(out io.Writer, cwd, home, settings string) {
	repo := absolutePath(cwd)
	if r, err := filepath.EvalSymlinks(repo); err == nil {
		repo = r
	}
	cfg, cfgErr := harness.LoadConfig(home)
	if cfgErr != nil {
		fmt.Fprintf(out, "aviso: %v\n", cfgErr)
	}
	res := harness.Resolve(repo, cfg)
	if home == "" {
		fmt.Fprintln(out, "home: desconhecido")
		fmt.Fprintln(out, "dica: não foi possível determinar a pasta do harness: defina DH_HOME, HOME ou USERPROFILE")
	} else {
		fmt.Fprintf(out, "home: %s\n", home)
	}
	fmt.Fprintf(out, "mode: %s\n", res.Mode)
	if res.Mode != "none" {
		fmt.Fprintf(out, "dir: %s\n", res.Dir)
		for _, name := range []string{"project.yaml", "MEMORY.md", "EPOCHAL.md", "RISKS.md"} {
			state := "ausente"
			if isFile(filepath.Join(res.Dir, name)) {
				state = "presente"
			}
			fmt.Fprintf(out, "%s: %s\n", name, state)
			if name == "MEMORY.md" && state == "presente" {
				printMemorySize(out, filepath.Join(res.Dir, name))
			}
		}
		if isFile(filepath.Join(res.Dir, harness.FactsFile)) {
			fmt.Fprintf(out, "%s: presente\n", harness.FactsFile)
			printFactsSize(out, filepath.Join(res.Dir, harness.FactsFile))
		}
	}
	printAgentsSize(out, repo)
	printLegacy(out, home, res)
	name, registered := cfg.Projects[repo]
	if res.Mode == "repo" {
		if registered && harness.IsHarness(filepath.Join(home, "projects", name)) {
			fmt.Fprintf(out, "aviso: %s e %s existem os dois: vale o interno\n",
				res.Dir, filepath.Join(home, "projects", name))
		}
		if !registered {
			fmt.Fprintf(out, "aviso: %s não está registrado em %s: não aparece em dh projects até o dh link\n",
				repo, filepath.Join(home, "config.yaml"))
		}
		if isFile(filepath.Join(res.Dir, "local.yaml")) && notIgnored(repo, ".harness/local.yaml") {
			fmt.Fprintln(out, "aviso: .harness/local.yaml não está ignorado pelo git")
		}
	}
	if res.Mode == "none" {
		fmt.Fprintln(out, "dica: não há harness para este diretório: rode /dh:setup (ou dh link)")
	}
	if home != "" && !within(repo, home) {
		if msg := settingsHint(settings, home); msg != "" {
			fmt.Fprintln(out, msg)
		}
	}
}

// printLegacy warns about the legacy `language:` line, `dashboard:` block and `conventions.code_language` key (config.yaml in home and project.yaml in the
// harness dir: read, ignored, never rewritten, exit unchanged).
func printLegacy(out io.Writer, home string, res harness.Resolved) {
	legacyHint := func(file string) {
		fmt.Fprintf(out, "aviso: `language` não existe mais e é ignorada (o kit é só pt-BR); pode apagar a linha de %s\n", file)
	}
	if home != "" {
		path := filepath.Join(home, "config.yaml")
		data, err := os.ReadFile(path)
		if err == nil && harness.HasLegacyLanguage(string(data)) {
			legacyHint(path)
		}
		if err == nil && harness.HasLegacyDashboard(string(data)) {
			fmt.Fprintf(out, "aviso: `dashboard.sprites` não existe mais e é ignorada (o dashboard saiu na 0.56.0); pode apagar o bloco `dashboard:` de %s\n", path)
		}
	}
	if res.Dir == "" {
		return
	}
	path := filepath.Join(res.Dir, "project.yaml")
	check, err := harness.ReadProjectCheck(path)
	if err != nil {
		fmt.Fprintf(out, "aviso: não foi possível ler %s: %v\n", path, err)
		return
	}
	if check.LegacyLanguage {
		legacyHint(path)
	}
	if check.LegacyCodeLanguage {
		fmt.Fprintf(out, "aviso: `conventions.code_language` não existe mais e é ignorada (commits e comentários de código são sempre em inglês); pode apagar a linha de %s\n", path)
	}
}

// memoryBudget is the MEMORY.md file budget in bytes (PRD-032 R7, R8).
const memoryBudget = 40000

func printMemorySize(out io.Writer, path string) {
	fi, err := os.Stat(path)
	if err != nil {
		fmt.Fprintf(out, "aviso: não foi possível ler o tamanho do MEMORY.md: %v\n", err)
		return
	}
	fmt.Fprintf(out, "tamanho do MEMORY.md: %d bytes\n", fi.Size())
	if fi.Size() > memoryBudget {
		fmt.Fprintf(out, "aviso: o MEMORY.md tem %d bytes, acima do orçamento de %d: rode /dh:consolidate-memory\n", fi.Size(), memoryBudget)
	}
}

// printFactsSize reports the size of FACTS.md and warns when it passes the ceilings of PRD-035 R5 (150 lines, 12 KB), like printMemorySize does for MEMORY.md.
// The file is listed only when it exists: a project that does not use it yet gets no line.
func printFactsSize(out io.Writer, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(out, "aviso: não foi possível ler o tamanho do %s: %v\n", harness.FactsFile, err)
		return
	}
	lines := 0
	if len(data) > 0 {
		lines = strings.Count(strings.TrimSuffix(string(data), "\n"), "\n") + 1
	}
	fmt.Fprintf(out, "tamanho do %s: %d linhas, %d bytes\n", harness.FactsFile, lines, len(data))
	if lines > harness.FactsMaxLines {
		fmt.Fprintf(out, "aviso: o %s tem %d linhas, acima do teto de %d: peça ao Coordenador a curadoria do arquivo\n", harness.FactsFile, lines, harness.FactsMaxLines)
	}
	if len(data) > harness.FactsMaxBytes {
		fmt.Fprintf(out, "aviso: o %s tem %d bytes, acima do teto de %d (12 KB): peça ao Coordenador a curadoria do arquivo\n", harness.FactsFile, len(data), harness.FactsMaxBytes)
	}
}

// agentsReview and codexLimit are the AGENTS.md ceilings in bytes: the first suggests a review, the second is Codex's default cut, which applies to the sum.
const (
	agentsReview = 24 * 1024
	codexLimit   = 32 * 1024
)

// printAgentsSize reports the root AGENTS.md size and the largest sum of AGENTS.md files on a path from the root down to a folder. It only warns.
func printAgentsSize(out io.Writer, dir string) {
	root, files := agentsFiles(dir)
	sizes := map[string]int64{} // folder, relative to root, to the size of its AGENTS.md
	for _, rel := range files {
		real, err := filepath.EvalSymlinks(filepath.Join(root, rel))
		if err != nil || !within(root, real) {
			continue
		}
		if fi, err := os.Stat(real); err == nil && fi.Mode().IsRegular() {
			sizes[filepath.Dir(rel)] = fi.Size()
		}
	}
	var best int64
	bestDir := ""
	for d := range sizes {
		var sum int64
		for p := d; ; p = filepath.Dir(p) {
			sum += sizes[p]
			if p == "." {
				break
			}
		}
		if bestDir == "" || sum > best || (sum == best && d < bestDir) {
			best, bestDir = sum, d
		}
	}
	if bestDir == "" {
		return
	}
	if n, ok := sizes["."]; ok {
		fmt.Fprintf(out, "tamanho do AGENTS.md: %d bytes\n", n)
	}
	fmt.Fprintf(out, "maior soma dos AGENTS.md num caminho: %d bytes (até %s)\n", best, filepath.ToSlash(filepath.Join(bestDir, "AGENTS.md")))
	switch {
	case best > codexLimit:
		fmt.Fprintf(out, "aviso: a soma dos AGENTS.md passa de %d bytes (32 KB): o Codex corta o que passar; peça ao Coordenador a avaliação (skill agents-review)\n", codexLimit)
	case best > agentsReview:
		fmt.Fprintf(out, "aviso: a soma dos AGENTS.md passa de %d bytes (24 KB): peça ao Coordenador a avaliação (skill agents-review)\n", agentsReview)
	}
}

// agentsFiles lists the AGENTS.md paths of the project, relative to the returned root. In a repository git does the pruning (ignored folders,
// nested worktrees and repositories); without one the tree is walked. Neither enters .git or symlinked folders.
func agentsFiles(dir string) (string, []string) {
	git := func(in string, args ...string) (string, error) {
		c := exec.Command("git", args...)
		c.Dir = in
		b, err := c.Output()
		return string(b), err
	}
	top, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return dir, walkAgents(dir)
	}
	root := filepath.FromSlash(strings.TrimSpace(top))
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	list, err := git(root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ":(glob)**/AGENTS.md")
	if err != nil {
		return root, walkAgents(root)
	}
	var files []string
	for _, f := range strings.Split(list, "\x00") {
		if f != "" && !skippedDir(filepath.Dir(filepath.FromSlash(f))) {
			files = append(files, filepath.FromSlash(f))
		}
	}
	return root, files
}

// skippedDir is true when a folder of the relative path holds dependencies, worktrees or git data.
func skippedDir(rel string) bool {
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		switch part {
		case ".git", "node_modules", "vendor", ".worktrees":
			return true
		}
	}
	return false
}

// walkAgents is the listing without git; unreadable folders are left out.
func walkAgents(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		switch {
		case err != nil:
		case d.IsDir() && path != root && skippedDir(rel):
			return filepath.SkipDir
		case !d.IsDir() && d.Name() == "AGENTS.md":
			files = append(files, rel)
		}
		return nil
	})
	return files
}

// notIgnored is true only when git answers "not ignored" (exit 1); no git or no repo is silent.
func notIgnored(dir, rel string) bool {
	git, err := exec.LookPath("git")
	if err != nil {
		return false
	}
	c := exec.Command(git, "check-ignore", "-q", rel)
	c.Dir = dir
	var ee *exec.ExitError
	return errors.As(c.Run(), &ee) && ee.ExitCode() == 1
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// settingsHint returns the R9 hint, or "" when additionalDirectories covers home.
func settingsHint(settings, home string) string {
	suggest := "~/.harness"
	if uh, err := os.UserHomeDir(); err != nil || home != filepath.Join(uh, ".harness") {
		suggest = home // custom DH_HOME
	}
	hint := func(why string) string {
		return fmt.Sprintf("dica: ~/.claude/settings.json %s que cubra %s; acrescente %q (o dh nunca escreve esse arquivo)", why, home, suggest)
	}
	missing := hint("não tem entrada em permissions.additionalDirectories")
	data, err := os.ReadFile(settings)
	if err != nil {
		return missing
	}
	var doc struct {
		Permissions struct {
			AdditionalDirectories []string `json:"additionalDirectories"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return hint("não pôde ser lido, então não se achou entrada em permissions.additionalDirectories")
	}
	userHome, _ := os.UserHomeDir()
	for _, e := range doc.Permissions.AdditionalDirectories {
		switch {
		case e == "~":
			e = userHome
		case strings.HasPrefix(e, "~/"):
			e = filepath.Join(userHome, e[2:])
		}
		e = os.ExpandEnv(e)
		if abs, err := filepath.Abs(e); err == nil && within(abs, home) {
			return ""
		}
	}
	return missing
}
