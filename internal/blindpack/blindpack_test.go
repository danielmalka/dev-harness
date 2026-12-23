package blindpack

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newRepo makes a repo with one commit; root is the private folder for packs, outside the repo.
func newRepo(t *testing.T) (repo, root string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo, root = filepath.Join(base, "repo"), filepath.Join(base, "private")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "init", "-q", "-b", "main")
	write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() int { return 1 }\n")
	write(t, filepath.Join(repo, ".gitignore"), "ignored.txt\n")
	gitT(t, repo, "add", ".")
	gitT(t, repo, "commit", "-q", "-m", "init")
	return repo, root
}

func start(t *testing.T, repo, root string) string {
	t.Helper()
	dir, err := Start(repo, root, "HEAD", [][]byte{[]byte("fix A\n"), []byte("also B")}, OriginMod, []byte("A returns 2\n"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func closePack(t *testing.T, repo, dir string) string {
	t.Helper()
	sum, _, _, err := Close(repo, dir)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func mustFail(t *testing.T, repo, dir, sum, want string) {
	t.Helper()
	_, err := Check(repo, dir, sum)
	if err == nil {
		t.Fatalf("Check passed, want failure with %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("Check error %q, want it to name %q", err, want)
	}
}

// reseal rewrites ANTES.sha256 (both copies) and the MANIFEST over the files as they are now, so a test can reach the check
// behind them; it returns the new MANIFEST sha.
func reseal(t *testing.T, repo, dir string) string {
	t.Helper()
	antes, err := sumFiles(dir, startFiles(dir))
	if err != nil {
		t.Fatal(err)
	}
	copyPath, err := antesCopy(repo, filepath.Base(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(dir, antesName), copyPath} {
		if err := os.WriteFile(p, antes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m, err := sumFiles(dir, packFiles(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), m, 0o600); err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(m)
	return hex.EncodeToString(s[:])
}

func fileHash(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestRoundTripWithNewFileKeepsIndex(t *testing.T) {
	repo, root := newRepo(t)
	index := filepath.Join(repo, ".git", "index")
	dir := start(t, repo, root)
	if fi, err := os.Stat(dir); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700) { // Windows has no POSIX modes
		t.Fatalf("pack dir mode: %v %v", fi, err)
	}
	write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() int { return 2 }\n")
	write(t, filepath.Join(repo, "b.go"), "package a\n\nfunc B() int { return 3 }\n")
	write(t, filepath.Join(repo, "ignored.txt"), "never in the diff\n")
	// A stale stat on a tracked file: an index refresh would rewrite the index here.
	old := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(repo, ".gitignore"), old, old)
	before := fileHash(t, index)

	sum := closePack(t, repo, dir)
	origin, err := Check(repo, dir, sum)
	if err != nil {
		t.Fatal(err)
	}
	if origin != OriginMod {
		t.Errorf("origin = %q", origin)
	}
	if after := fileHash(t, index); after != before {
		t.Error("the index changed: the diff must not write it")
	}
	patch, _ := os.ReadFile(filepath.Join(dir, "diff.patch"))
	for _, want := range []string{"diff --git a/a.go b/a.go", "+func A() int { return 2 }", "diff --git a/b.go b/b.go", "new file mode", "+func B() int { return 3 }"} {
		if !bytes.Contains(patch, []byte(want)) {
			t.Errorf("diff.patch misses %q:\n%s", want, patch)
		}
	}
	if bytes.Contains(patch, []byte("ignored.txt")) {
		t.Error("diff.patch has an ignored file")
	}
	manifest, _ := os.ReadFile(filepath.Join(dir, manifestName))
	for _, name := range []string{"ANTES.sha256", "base.txt", "criterio.md", "diff.patch", "pedido.md", "pedido.origem", "pedido.shas"} {
		if !bytes.Contains(manifest, []byte("  "+name+"\n")) {
			t.Errorf("MANIFEST misses %s:\n%s", name, manifest)
		}
	}
	pedido, _ := os.ReadFile(filepath.Join(dir, "pedido.md"))
	if string(pedido) != "fix A\n\n"+Separator+"\nalso B" {
		t.Errorf("pedido.md = %q", pedido)
	}
}

func TestBaseAfterBuilderCommit(t *testing.T) {
	repo, root := newRepo(t)
	dir := start(t, repo, root)
	write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() int { return 2 }\n")
	gitT(t, repo, "commit", "-q", "-am", "builder")
	sum := closePack(t, repo, dir)
	if _, err := Check(repo, dir, sum); err != nil {
		t.Fatal(err)
	}
	patch, _ := os.ReadFile(filepath.Join(dir, "diff.patch"))
	if !bytes.Contains(patch, []byte("+func A() int { return 2 }")) {
		t.Errorf("the diff lost the committed change: base must be the sha, not HEAD:\n%s", patch)
	}
}

func TestCheckFailures(t *testing.T) {
	cases := []struct {
		name string
		edit func(t *testing.T, repo, dir, sum string) string // returns the sha to check with
		want string
	}{
		{"wrong manifest sha", func(t *testing.T, repo, dir, sum string) string { return strings.Repeat("0", 64) }, "MANIFEST.sha256"},
		{"repo file changed after fechar", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(repo, "a.go"), "package a\n")
			return sum
		}, "diff.patch"},
		{"pedido.md edited", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "pedido.md"), "paraphrased")
			return sum
		}, "pedido.md"},
		{"pedido.md edited and manifest redone by fechar", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "pedido.md"), "paraphrased")
			return closePack(t, repo, dir)
		}, "pedido.md"},
		{"criterio.md edited after the builder", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "criterio.md"), "the builder's own words")
			return closePack(t, repo, dir)
		}, "criterio.md"},
		{"pedido.md is not the concatenation of the parts", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "pedido.md"), "fix A\n\n"+Separator+"\nalso C")
			return reseal(t, repo, dir)
		}, "pedido.md"},
		{"ANTES copy diverges", func(t *testing.T, repo, dir, sum string) string {
			p, _ := antesCopy(repo, filepath.Base(dir))
			write(t, p, "x")
			return sum
		}, "ANTES.sha256"},
		{"ANTES copy missing", func(t *testing.T, repo, dir, sum string) string {
			p, _ := antesCopy(repo, filepath.Base(dir))
			os.Remove(p)
			return sum
		}, "ANTES.sha256"},
		{"summarized diff", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "diff.patch"), "A now returns 2; 5 new cases\n")
			return reseal(t, repo, dir)
		}, "diff.patch"},
		{"extra file in the pack", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "relato.md"), "builder report")
			return sum
		}, "relato.md"},
		{"git error", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "base.txt"), "ref: HEAD\nsha: "+strings.Repeat("e", 40)+"\n")
			return reseal(t, repo, dir)
		}, "git"},
		{"origin swapped", func(t *testing.T, repo, dir, sum string) string {
			write(t, filepath.Join(dir, "pedido.origem"), "declarada\n")
			return closePack(t, repo, dir)
		}, "pedido.origem"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, root := newRepo(t)
			dir := start(t, repo, root)
			write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() int { return 2 }\n")
			sum := closePack(t, repo, dir)
			mustFail(t, repo, dir, c.edit(t, repo, dir, sum), c.want)
		})
	}
}

func TestCheckOutsideGitFails(t *testing.T) {
	repo, root := newRepo(t)
	dir := start(t, repo, root)
	sum := closePack(t, repo, dir)
	if _, err := Check(t.TempDir(), dir, sum); err == nil {
		t.Fatal("Check outside a git repo passed")
	}
}

func TestWorktreeCopyLivesInCommonDir(t *testing.T) {
	repo, root := newRepo(t)
	wt := filepath.Join(filepath.Dir(repo), "wt")
	gitT(t, repo, "worktree", "add", "-q", "-b", "feat", wt)
	if fi, err := os.Stat(filepath.Join(wt, ".git")); err != nil || fi.IsDir() {
		t.Fatalf("worktree .git should be a file: %v %v", fi, err)
	}
	dir := start(t, wt, root)
	copyPath := filepath.Join(repo, ".git", "dh-pacote-cego", filepath.Base(dir), "ANTES.sha256")
	if _, err := os.Stat(copyPath); err != nil {
		t.Fatalf("ANTES copy not in the common dir: %v", err)
	}
	write(t, filepath.Join(wt, "c.go"), "package a\n")
	sum := closePack(t, wt, dir)
	if _, err := Check(wt, dir, sum); err != nil {
		t.Fatal(err)
	}
	if out := gitT(t, wt, "status", "--porcelain"); strings.Contains(out, "pacote") || strings.Contains(out, "ANTES") {
		t.Errorf("the pack leaked into the tree: %s", out)
	}
}

func TestCleanAndSweep(t *testing.T) {
	repo, root := newRepo(t)
	oldDir := start(t, repo, root)
	keep := start(t, repo, root)
	oldCopy, _ := antesCopy(repo, filepath.Base(oldDir))
	past := time.Now().Add(-25 * time.Hour)
	for _, p := range []string{oldDir, filepath.Dir(oldCopy)} {
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(root, "prompt-1.txt") // a private file of the mod: not a pack, never swept
	write(t, other, "owner text")
	os.Chtimes(other, past, past)

	fresh := start(t, repo, root)
	for _, p := range []string{oldDir, filepath.Dir(oldCopy)} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s older than 24 h was not swept", p)
		}
	}
	for _, p := range []string{keep, other} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s should stay: %v", p, err)
		}
	}

	n, err := Clean(repo, fresh)
	if err != nil || n != 2 {
		t.Fatalf("Clean = %d, %v", n, err)
	}
	freshCopy, _ := antesCopy(repo, filepath.Base(fresh))
	for _, p := range []string{fresh, filepath.Dir(freshCopy)} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("Clean left %s", p)
		}
	}
	if _, err := Clean(repo, repo); err == nil {
		t.Error("Clean accepted a folder that is not a pack")
	}
}

func TestStartRefuses(t *testing.T) {
	repo, root := newRepo(t)
	for name, parts := range map[string][][]byte{
		"no part":           nil,
		"empty part":        {[]byte("")},
		"separator in part": {[]byte("a\n" + Separator + "\nb")},
	} {
		if _, err := Start(repo, root, "HEAD", parts, OriginDeclared, nil, time.Now()); err == nil {
			t.Errorf("%s: Start passed", name)
		}
	}
	if _, err := Start(repo, filepath.Join(repo, "inside"), "HEAD", [][]byte{[]byte("x")}, OriginDeclared, nil, time.Now()); err == nil {
		t.Error("Start accepted a pack folder inside the repo")
	}
	if _, err := Start(repo, root, "--output=x", [][]byte{[]byte("x")}, OriginDeclared, nil, time.Now()); err == nil {
		t.Error("Start accepted a base that looks like an option")
	}
}

func TestSweepKeepsForeignPrefixedFolder(t *testing.T) {
	repo, root := newRepo(t)
	foreign := filepath.Join(root, Prefix+"x") // named like a pack, but no ANTES.sha256: not ours
	write(t, filepath.Join(foreign, "keep.txt"), "owner data")
	past := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(foreign, past, past); err != nil {
		t.Fatal(err)
	}
	start(t, repo, root)
	if _, err := os.Stat(filepath.Join(foreign, "keep.txt")); err != nil {
		t.Errorf("sweep removed a folder that is not a pack: %v", err)
	}
}

func TestStartKeepsModeOfExistingRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX modes")
	}
	repo, root := newRepo(t)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o755); err != nil {
		t.Fatal(err)
	}
	start(t, repo, root)
	if info, err := os.Stat(root); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("existing root mode changed: %v %v", info.Mode().Perm(), err)
	}
	fresh := filepath.Join(filepath.Dir(root), "fresh")
	start(t, repo, fresh)
	if info, err := os.Stat(fresh); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("new root mode = %v, want 0700 (%v)", info.Mode().Perm(), err)
	}
}

func TestStartRefusesRootInsideRepoThroughSymlink(t *testing.T) {
	repo, _ := newRepo(t)
	alias := filepath.Join(filepath.Dir(repo), "alias") // alias -> repo, so alias/packs is inside the repo
	if err := os.Symlink(repo, alias); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	inside := filepath.Join(alias, "packs")
	if _, err := Start(repo, inside, "HEAD", [][]byte{[]byte("x")}, OriginDeclared, nil, time.Now()); err == nil {
		t.Error("Start accepted a pack folder inside the repo through a symlink")
	}
	if _, err := os.Stat(filepath.Join(repo, "packs")); !os.IsNotExist(err) {
		t.Error("Start created the pack folder inside the repo")
	}
}

func TestCloseNamesNestedRepo(t *testing.T) {
	repo, root := newRepo(t)
	dir := start(t, repo, root)
	nested := filepath.Join(repo, "vendor", "sub")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, nested, "init", "-q")
	write(t, filepath.Join(nested, "f.txt"), "x\n")
	_, _, _, err := Close(repo, dir)
	if err == nil {
		t.Fatal("Close passed with a nested repo among the untracked")
	}
	if !strings.Contains(err.Error(), "vendor/sub") || !strings.Contains(err.Error(), "aninhado") {
		t.Errorf("Close error %q does not name the path and the reason", err)
	}
}

// PRD-037 D: the verdict is a MANIFEST entry: sealed by Close, checked by Check, and refused when added or edited afterwards.
func TestVerdictIsSealedInManifest(t *testing.T) {
	repo, root := newRepo(t)
	dir := start(t, repo, root)
	write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() int { return 2 }\n")
	if err := SetVerdict(dir, []byte("veredito: provado\n")); err != nil {
		t.Fatal(err)
	}
	sum, _, _, err := Close(repo, dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Check(repo, dir, sum); err != nil {
		t.Fatalf("a sealed verdict must check: %v", err)
	}
	write(t, filepath.Join(dir, VerdictName), "veredito: provado\nextra\n")
	if _, err := Check(repo, dir, sum); err == nil {
		t.Errorf("an edited verdict must fail the check")
	}
	if err := SetVerdict(dir, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(repo, dir, sum); err == nil {
		t.Errorf("a removed verdict must fail the old MANIFEST")
	}
	if sum, _, _, err = Close(repo, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(repo, dir, sum); err != nil {
		t.Errorf("a pack closed again without verdict must check: %v", err)
	}
	if err := SetVerdict(filepath.Join(root, "x"), []byte("v")); err == nil {
		t.Errorf("SetVerdict on a non-pack must fail")
	}
}
