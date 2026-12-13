package harness

import "path/filepath"

// MetricsDir is <home>/metrics/<name>, the folder of the coordinator's triage log (docs/contrato.md section 4).
// It is "" for an empty home or an invalid name, and creates nothing: the coordinator makes it on the first write.
func MetricsDir(home, name string) string {
	if home == "" || !validName(name) {
		return ""
	}
	return filepath.Join(home, "metrics", name)
}

// MetricsName is the folder name for a repository: the name registered for its main checkout, else the basename of that
// checkout, else "". The caller passes the main checkout for a linked worktree, so every worktree of a repo shares one folder.
func MetricsName(registered, mainCheckout string) string {
	if validName(registered) {
		return registered
	}
	if base := filepath.Base(mainCheckout); validName(base) {
		return base
	}
	return ""
}
