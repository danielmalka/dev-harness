package harness

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	// macOS links /var to /private/var and Windows runners give TEMP in 8.3 form, while dh and git report the real path.
	real, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		os.Setenv(k, real)
	}
	os.Exit(m.Run())
}
