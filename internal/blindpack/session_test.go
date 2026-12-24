package blindpack

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The owner's prompt lands in a private file (600) of a folder dh made private (700), outside the repo.
func TestSaveRequestPrivate(t *testing.T) {
	repo, root := newRepo(t)
	sess := filepath.Join(root, SessionPrefix+"abc")
	path, sum, err := SaveRequest(repo, sess, []byte("rename foo\n"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != sess {
		t.Fatalf("path %s not in %s", path, sess)
	}
	s := sha256.Sum256([]byte("rename foo\n"))
	if sum != hex.EncodeToString(s[:]) {
		t.Fatalf("sha %s", sum)
	}
	for p, want := range map[string]os.FileMode{sess: 0o700, path: 0o600} {
		info, err := os.Stat(p)
		if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != want) { // Windows has no POSIX modes
			t.Fatalf("%s: mode %v, want %v (%v)", p, info.Mode().Perm(), want, err)
		}
	}
	// a second prompt goes to the same folder, in its own file
	path2, _, err := SaveRequest(repo, sess, []byte("ok"))
	if err != nil || path2 == path || filepath.Dir(path2) != sess {
		t.Fatalf("second: %s %v", path2, err)
	}
	// the saved file is a valid --pedido-arquivo for iniciar into the same folder
	if _, err := Start(repo, sess, "HEAD", [][]byte{[]byte("rename foo\n")}, OriginMod, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestSaveRequestRefuses(t *testing.T) {
	repo, root := newRepo(t)
	foreign := filepath.Join(root, SessionPrefix+"foreign")
	if err := os.MkdirAll(foreign, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		dir  string
		text string
	}{
		"inside the repo":         {filepath.Join(repo, "x", SessionPrefix+"a"), "x"},
		"empty prompt":            {filepath.Join(root, SessionPrefix+"b"), " \n"},
		"separator line":          {filepath.Join(root, SessionPrefix+"c"), "a\n" + Separator + "\nb"},
		"folder dh did not make":  {foreign, "x"},
		"name without the prefix": {filepath.Join(root, "other"), "x"},
	}
	for name, c := range cases {
		if _, _, err := SaveRequest(repo, c.dir, []byte(c.text)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if entries, _ := os.ReadDir(foreign); len(entries) != 0 {
		t.Fatalf("wrote into a folder dh did not make: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(repo, "x")); err == nil {
		t.Fatal("created a folder inside the repo")
	}
}

// limpar-sessao removes the session folder and the dead sessions (older than MaxAge) next to it, and only folders dh made.
func TestCleanSession(t *testing.T) {
	repo, root := newRepo(t)
	mk := func(name string) string {
		dir := filepath.Join(root, SessionPrefix+name)
		if _, _, err := SaveRequest(repo, dir, []byte("x")); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	cur, dead, live := mk("cur"), mk("dead"), mk("live")
	if _, err := Start(repo, cur, "HEAD", [][]byte{[]byte("x")}, OriginMod, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(root, SessionPrefix+"foreign") // no marker: never ours
	pack := filepath.Join(root, Prefix+"old")               // a pack name, not a session
	for _, d := range []string{foreign, pack} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-MaxAge - time.Hour)
	for _, d := range []string{dead, foreign, pack} {
		os.Chtimes(d, old, old)
	}
	n, err := CleanSession(cur, time.Now())
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	for d, want := range map[string]bool{cur: false, dead: false, live: true, foreign: true, pack: true} {
		if _, err := os.Stat(d); (err == nil) != want {
			t.Errorf("%s exists=%v, want %v", d, err == nil, want)
		}
	}
	// a folder that is gone is fine (the sweep still runs); a folder dh did not make is refused
	if _, err := CleanSession(cur, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := CleanSession(foreign, time.Now()); err == nil || !strings.Contains(err.Error(), "dh") {
		t.Fatalf("foreign: %v", err)
	}
	if _, err := CleanSession(filepath.Join(root, "other"), time.Now()); err == nil {
		t.Fatal("name without the prefix accepted")
	}
}

// The first prompt of a new session sweeps the dead sessions next to it: a crashed session never runs limpar-sessao.
func TestSaveRequestSweeps(t *testing.T) {
	repo, root := newRepo(t)
	dead, live := filepath.Join(root, SessionPrefix+"dead"), filepath.Join(root, SessionPrefix+"live")
	for _, d := range []string{dead, live} {
		if _, _, err := SaveRequest(repo, d, []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-MaxAge - time.Hour)
	os.Chtimes(dead, old, old)
	if _, _, err := SaveRequest(repo, filepath.Join(root, SessionPrefix+"new"), []byte("y")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dead); err == nil {
		t.Error("dead session kept")
	}
	if _, err := os.Stat(live); err != nil {
		t.Errorf("live session removed: %v", err)
	}
}
