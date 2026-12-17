package harness

import "path/filepath"

// GlobalDir is <home>/projects/<name>, the project's always-global folder (PRD-040), or "" for an
// empty home or invalid name. Creates nothing.
func GlobalDir(home, name string) string {
	if home == "" || !validName(name) {
		return ""
	}
	return filepath.Join(home, "projects", name)
}
