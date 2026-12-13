package main

import (
	"path/filepath"
	"strings"
)

// installedDhCacheMarker identifies the bin of a dh plugin installed on the host
// (<home>/.claude/plugins/cache/dev-harness/<plugin>/<version>/bin).
const installedDhCacheMarker = "/plugins/cache/dev-harness/"

// envPath returns the PATH value of env, or "" when it has none.
func envPath(env []string) string {
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, "PATH="); ok {
			return value
		}
	}
	return ""
}

// dropInstalledDhBins removes the installed dh plugin's bin from a PATH value. The eval child inherits
// the host PATH, so a dh installed on the host (an older version) would answer in place of the plugin
// under test and every measure would run against the wrong dh (card 440, pilots 1 and 2).
func dropInstalledDhBins(path string) string {
	kept := []string{}
	for _, dir := range filepath.SplitList(path) {
		if strings.Contains(filepath.ToSlash(dir)+"/", installedDhCacheMarker) {
			continue
		}
		kept = append(kept, dir)
	}
	return strings.Join(kept, string(filepath.ListSeparator))
}

// setPath returns a copy of env with exactly one PATH entry, the given one.
func setPath(env []string, path string) []string {
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, "PATH=") {
			out = append(out, entry)
		}
	}
	return append(out, "PATH="+path)
}

// withPluginBin returns a copy of env whose PATH starts with the bin of the staged plugin of one call,
// so `dh` resolves to the package under test whatever the host has installed.
func withPluginBin(env []string, pluginDir string) []string {
	path := filepath.Join(pluginDir, "bin")
	if rest := envPath(env); rest != "" {
		path += string(filepath.ListSeparator) + rest
	}
	return setPath(env, path)
}
