package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain isolates every test from the real ~/.harness (config is read by validate).
func TestMain(m *testing.M) {
	// macOS links /var to /private/var and Windows runners give TEMP in 8.3 form, while dh and git report the real path.
	real, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		os.Setenv(k, real)
	}
	dir, err := os.MkdirTemp("", "dh-home-")
	if err != nil {
		panic(err)
	}
	os.Setenv("DH_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
