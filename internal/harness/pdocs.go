package harness

import (
	"os"
	"path/filepath"
)

// PdocsDir is <home>/projects/<name>/pdocs, or "" for an empty home or invalid name. Creates nothing.
func PdocsDir(home, name string) string {
	g := GlobalDir(home, name)
	if g == "" {
		return ""
	}
	return filepath.Join(g, "pdocs")
}

// IsHarness: dir is a directory that is not a global-data-only folder (PRD-017 R2, PRD-040). Such a
// folder has pdocs/, mocks/ or local.yaml and none of the six harness records; an empty folder
// still counts as harness.
func IsHarness(dir string) bool {
	if !isDir(dir) {
		return false
	}
	for _, n := range []string{"project.yaml", "MEMORY.md", "EPOCHAL.md", "RISKS.md", "tasks", "prd"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			return true
		}
	}
	if st, err := os.Stat(filepath.Join(dir, "local.yaml")); err == nil && !st.IsDir() {
		return false
	}
	return !isDir(filepath.Join(dir, "pdocs")) && !isDir(filepath.Join(dir, "mocks"))
}
