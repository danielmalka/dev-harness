// Package blindpack builds and checks the blind review pack of card 440 (`dh pacote-cego`): the files a blind checker reads,
// written by the machine from files and frozen by sha256, so the coordinator never types their content. It is the portable
// layer: it works without the Claude Code mod, in any runtime with a shell and git.
package blindpack

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// Prefix names every pack folder; sweep and Clean only touch folders with it.
	Prefix = "pacote-"
	// Separator is the fixed line between two parts of pedido.md.
	Separator = "--- dh pacote-cego: parte seguinte ---"
	// MaxAge is the age past which Start sweeps a pack and its ANTES copy.
	MaxAge = 24 * time.Hour

	OriginMod      = "mod"
	OriginDeclared = "declarada"

	antesName    = "ANTES.sha256"
	manifestName = "MANIFEST.sha256"
	// VerdictName is the optional proof verdict `dh triagem depois` leaves in the pack (PRD-037 D): when present it is a
	// MANIFEST entry like diff.patch, so a verdict added or edited after the pack closed fails `Check`.
	VerdictName = "veredito.txt"
	copiesDir   = "dh-pacote-cego"
)

var (
	// startNames are the files Start writes and ANTES.sha256 freezes; criterio.md is optional.
	startNames = []string{"base.txt", "criterio.md", "pedido.md", "pedido.origem", "pedido.shas"}
	hexSHA     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	sumLine    = regexp.MustCompile(`^([0-9a-f]{64})  ([A-Za-z0-9._]+)$`)
)

// DefaultRoot is the private folder for packs when no runtime gives one (no mod): outside any repo.
func DefaultRoot() string { return filepath.Join(os.TempDir(), "dh-pacote-cego") }

// git runs git in dir without optional locks (no opportunistic index write). okOne accepts exit 1, which is the
// normal exit of `git diff --no-index` when the files differ.
func git(dir string, okOne bool, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !(okOne && errors.As(err, &exit) && exit.ExitCode() == 1) {
		return nil, fmt.Errorf("git %s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func gitLine(dir string, args ...string) (string, error) {
	out, err := git(dir, false, args...)
	return strings.TrimSpace(string(out)), err
}

func toplevel(repo string) (string, error) { return gitLine(repo, "rev-parse", "--show-toplevel") }

func resolve(top, ref string) (string, error) {
	if ref == "" || strings.HasPrefix(ref, "-") || strings.ContainsAny(ref, "\n\r") {
		return "", fmt.Errorf("base inválida: %q", ref)
	}
	return gitLine(top, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
}

// antesCopy is the second copy of ANTES.sha256: $(git rev-parse --git-common-dir)/dh-pacote-cego/<id>/, outside the tree
// and the diff, and shared by every worktree of the repo.
func antesCopy(repo, id string) (string, error) {
	common, err := gitLine(repo, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return filepath.Join(common, copiesDir, id, antesName), nil
}

// Diff is the single diff recipe of the pack, for dh, the mod and the checker alike: the tracked changes against base, then
// each untracked, non-ignored file in alphabetical order as a new file. It never writes the index (no `git add -N`).
func Diff(repo, base string) ([]byte, error) {
	top, err := toplevel(repo)
	if err != nil {
		return nil, err
	}
	sha, err := resolve(top, base)
	if err != nil {
		return nil, err
	}
	// Plumbing on purpose: the porcelain `git diff <sha>` refreshes and rewrites the index even with GIT_OPTIONAL_LOCKS=0.
	out, err := git(top, false, "diff-index", "-p", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", sha, "--")
	if err != nil {
		return nil, err
	}
	others, err := git(top, false, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	names := strings.Split(strings.TrimSuffix(string(others), "\x00"), "\x00")
	sort.Strings(names)
	for _, name := range names {
		if name == "" {
			continue
		}
		if strings.HasSuffix(name, "/") { // ls-files lists a nested repo as a folder; diff --no-index would drop it silently
			return nil, fmt.Errorf("não rastreado %s é um repositório git aninhado: o diff não o cobre; versione-o, ignore-o ou remova-o", name)
		}
		one, err := git(top, true, "diff", "--no-index", "--no-color", "--no-ext-diff", "--no-textconv", "--", os.DevNull, name)
		if err != nil {
			return nil, err
		}
		out = append(out, one...)
	}
	return out, nil
}

// sumFiles writes `<sha256>  <name>` per file, in the order given (sorted by the callers).
func sumFiles(dir string, names []string) ([]byte, error) {
	var b bytes.Buffer
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		s := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(s[:]), n)
	}
	return b.Bytes(), nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// startFiles are the Start files present in dir; packFiles adds ANTES.sha256 and diff.patch (sorted).
func startFiles(dir string) []string {
	var out []string
	for _, n := range startNames {
		if n != "criterio.md" || exists(filepath.Join(dir, n)) {
			out = append(out, n)
		}
	}
	return out
}

func packFiles(dir string) []string {
	out := append(startFiles(dir), antesName, "diff.patch")
	if exists(filepath.Join(dir, VerdictName)) {
		out = append(out, VerdictName)
	}
	sort.Strings(out)
	return out
}

// Start creates the pack before the builder runs, in a new folder under root (private, outside the repo), and returns the
// folder. It also sweeps packs and ANTES copies older than MaxAge. criterio is nil when there is none.
func Start(repo, root, base string, parts [][]byte, origin string, criterio []byte, now time.Time) (dir string, err error) {
	if origin != OriginMod && origin != OriginDeclared {
		return "", fmt.Errorf("origem inválida: %q", origin)
	}
	if len(parts) == 0 {
		return "", errors.New("pedido sem partes")
	}
	for i, p := range parts {
		if len(bytes.TrimSpace(p)) == 0 || bytes.Contains(p, []byte(Separator)) {
			return "", fmt.Errorf("parte %d do pedido vazia ou com a linha separadora", i+1)
		}
	}
	top, err := toplevel(repo)
	if err != nil {
		return "", err
	}
	sha, err := resolve(top, base)
	if err != nil {
		return "", err
	}
	if root, err = filepath.Abs(root); err != nil {
		return "", err
	}
	if inside, err := within(top, root); err != nil || inside {
		if err == nil {
			err = fmt.Errorf("a pasta do pacote fica dentro do repo: %s", root)
		}
		return "", err
	}
	if !exists(root) { // only a folder dh creates is made private; an existing one keeps the owner's mode
		if err := os.MkdirAll(root, 0o700); err != nil {
			return "", err
		}
		if err := os.Chmod(root, 0o700); err != nil {
			return "", err
		}
	}
	copyPath, err := antesCopy(top, "x")
	if err != nil {
		return "", err
	}
	copyRoot := filepath.Dir(filepath.Dir(copyPath))
	sweep(root, true, now)
	sweep(copyRoot, false, now)

	if dir, err = os.MkdirTemp(root, Prefix); err != nil {
		return "", err
	}
	copyPath = filepath.Join(copyRoot, filepath.Base(dir), antesName)
	defer func() {
		if err != nil { // never leave a half pack with the owner's text behind
			os.RemoveAll(dir)
			os.RemoveAll(filepath.Dir(copyPath))
			dir = ""
		}
	}()
	var shas bytes.Buffer
	for _, p := range parts {
		s := sha256.Sum256(p)
		fmt.Fprintf(&shas, "%s\n", hex.EncodeToString(s[:]))
	}
	files := map[string][]byte{
		"pedido.md":     bytes.Join(parts, []byte("\n"+Separator+"\n")),
		"pedido.shas":   shas.Bytes(),
		"pedido.origem": []byte(origin + "\n"),
		"base.txt":      []byte("ref: " + base + "\nsha: " + sha + "\n"),
	}
	if criterio != nil {
		files["criterio.md"] = criterio
	}
	for name, data := range files {
		if err = os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return dir, err
		}
	}
	antes, err := sumFiles(dir, startFiles(dir))
	if err != nil {
		return dir, err
	}
	if err = os.WriteFile(filepath.Join(dir, antesName), antes, 0o600); err != nil {
		return dir, err
	}
	if err = os.MkdirAll(filepath.Dir(copyPath), 0o700); err != nil {
		return dir, err
	}
	err = os.WriteFile(copyPath, antes, 0o600)
	return dir, err
}

// sweep removes the folders of root older than MaxAge; with packsOnly, only real packs (isPack), since the mod keeps the
// owner's private prompt files next to the packs and a folder merely named with Prefix is not ours.
func sweep(root string, packsOnly bool, now time.Time) {
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if !e.IsDir() || (packsOnly && isPack(filepath.Join(root, e.Name())) != nil) {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > MaxAge {
			os.RemoveAll(filepath.Join(root, e.Name()))
		}
	}
}

func baseSHA(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "base.txt"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if sha, ok := strings.CutPrefix(line, "sha: "); ok {
			return sha, nil
		}
	}
	return "", errors.New("base.txt sem a linha sha")
}

// SetVerdict writes the proof verdict of the pack, or removes it when data is nil. Close seals it into the MANIFEST.
func SetVerdict(dir string, data []byte) error {
	if err := isPack(dir); err != nil {
		return err
	}
	p := filepath.Join(dir, VerdictName)
	if data == nil {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return os.WriteFile(p, data, 0o600)
}

// Close writes diff.patch and MANIFEST.sha256 after the builder (again in the same folder on a second pass) and returns the
// MANIFEST sha256 plus the size signals of the diff: files and changed lines.
func Close(repo, dir string) (sum string, files, lines int, err error) {
	if err := isPack(dir); err != nil {
		return "", 0, 0, err
	}
	sha, err := baseSHA(dir)
	if err != nil {
		return "", 0, 0, err
	}
	patch, err := Diff(repo, sha)
	if err != nil {
		return "", 0, 0, err
	}
	if err := os.WriteFile(filepath.Join(dir, "diff.patch"), patch, 0o600); err != nil {
		return "", 0, 0, err
	}
	manifest, err := sumFiles(dir, packFiles(dir))
	if err != nil {
		return "", 0, 0, err
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), manifest, 0o600); err != nil {
		return "", 0, 0, err
	}
	files, lines = signals(patch)
	s := sha256.Sum256(manifest)
	return hex.EncodeToString(s[:]), files, lines, nil
}

// signals counts the files and the added plus removed lines of a patch (only inside hunks, so headers never count).
func signals(patch []byte) (files, lines int) {
	inHunk := false
	for _, l := range strings.Split(string(patch), "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			files++
			inHunk = false
		case strings.HasPrefix(l, "@@"):
			inHunk = true
		case inHunk && (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")):
			lines++
		}
	}
	return files, lines
}

func isPack(dir string) error {
	if !strings.HasPrefix(filepath.Base(dir), Prefix) || !exists(filepath.Join(dir, antesName)) {
		return fmt.Errorf("não é um pacote cego: %s", dir)
	}
	return nil
}

// parseSums reads `<sha256>  <name>` lines into a map, refusing any other line.
func parseSums(data []byte, file string) (map[string]string, error) {
	out := map[string]string{}
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		m := sumLine.FindStringSubmatch(l)
		if m == nil {
			return nil, fmt.Errorf("%s com linha inválida: %q", file, l)
		}
		out[m[2]] = m[1]
	}
	return out, nil
}

// matchSums requires the listed names to be exactly want, each with the sha256 of the file as it is now.
func matchSums(dir string, listed map[string]string, file string, want []string) error {
	if len(listed) != len(want) {
		return fmt.Errorf("%s não lista os arquivos do pacote: %d em vez de %d", file, len(listed), len(want))
	}
	for _, n := range want {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return fmt.Errorf("%s: %v", n, err)
		}
		s := sha256.Sum256(data)
		if listed[n] != hex.EncodeToString(s[:]) {
			return fmt.Errorf("%s não bate com o %s", n, file)
		}
	}
	return nil
}

// Check verifies a closed pack against the MANIFEST sha the checker was given and returns the origin of the request.
// Any error (a mismatch, a missing file, git failing) is a refusal: the checker returns blocked, never a verdict.
func Check(repo, dir, manifestSHA string) (origin string, err error) {
	if err := isPack(dir); err != nil {
		return "", err
	}
	if !hexSHA.MatchString(manifestSHA) {
		return "", fmt.Errorf("sha do MANIFEST inválido: %q", manifestSHA)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, manifestName))
	if err != nil {
		return "", err
	}
	if s := sha256.Sum256(manifest); hex.EncodeToString(s[:]) != manifestSHA {
		return "", errors.New("MANIFEST.sha256 não bate com o sha informado")
	}
	listed, err := parseSums(manifest, manifestName)
	if err != nil {
		return "", err
	}
	if err := matchSums(dir, listed, manifestName, packFiles(dir)); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if _, ok := listed[e.Name()]; !ok && e.Name() != manifestName {
			return "", fmt.Errorf("%s está no pacote e fora do MANIFEST", e.Name())
		}
	}

	// ANTES is frozen before the builder and kept twice; the copy outside the pack catches an edit made after the builder.
	antes, err := os.ReadFile(filepath.Join(dir, antesName))
	if err != nil {
		return "", err
	}
	copyPath, err := antesCopy(repo, filepath.Base(dir))
	if err != nil {
		return "", err
	}
	if c, err := os.ReadFile(copyPath); err != nil || !bytes.Equal(c, antes) {
		return "", fmt.Errorf("ANTES.sha256 diverge da cópia em %s", copyPath)
	}
	frozen, err := parseSums(antes, antesName)
	if err != nil {
		return "", err
	}
	if err := matchSums(dir, frozen, antesName, startFiles(dir)); err != nil {
		return "", err
	}

	if err := checkParts(dir); err != nil {
		return "", err
	}
	o, err := os.ReadFile(filepath.Join(dir, "pedido.origem"))
	if err != nil {
		return "", err
	}
	if origin = strings.TrimSpace(string(o)); origin != OriginMod && origin != OriginDeclared {
		return "", fmt.Errorf("pedido.origem inválida: %q", origin)
	}
	sha, err := baseSHA(dir)
	if err != nil {
		return "", err
	}
	now, err := Diff(repo, sha)
	if err != nil {
		return "", err
	}
	if patch, err := os.ReadFile(filepath.Join(dir, "diff.patch")); err != nil || !bytes.Equal(patch, now) {
		return "", errors.New("diff.patch não é o diff real contra a base")
	}
	return origin, nil
}

// checkParts requires pedido.md to be the parts of pedido.shas, in order, joined by the separator line.
func checkParts(dir string) error {
	pedido, err := os.ReadFile(filepath.Join(dir, "pedido.md"))
	if err != nil {
		return err
	}
	shas, err := os.ReadFile(filepath.Join(dir, "pedido.shas"))
	if err != nil {
		return err
	}
	want := strings.Fields(string(shas))
	parts := bytes.Split(pedido, []byte("\n"+Separator+"\n"))
	if len(parts) != len(want) {
		return fmt.Errorf("pedido.md tem %d partes e pedido.shas %d", len(parts), len(want))
	}
	for i, p := range parts {
		if s := sha256.Sum256(p); hex.EncodeToString(s[:]) != want[i] {
			return fmt.Errorf("pedido.md: a parte %d não é a do pedido.shas", i+1)
		}
	}
	return nil
}

// Clean removes a pack and its ANTES copy and returns how many of the two it removed. It refuses a folder that is not a pack.
func Clean(repo, dir string) (int, error) {
	if !strings.HasPrefix(filepath.Base(dir), Prefix) {
		return 0, fmt.Errorf("não é um pacote cego: %s", dir)
	}
	if exists(dir) {
		if err := isPack(dir); err != nil {
			return 0, err
		}
	}
	copyPath, err := antesCopy(repo, filepath.Base(dir))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, p := range []string{dir, filepath.Dir(copyPath)} {
		if exists(p) {
			if err := os.RemoveAll(p); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}
