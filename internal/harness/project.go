package harness

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ProjectCheck is what the kit reads from the project.yaml of a harness dir. The file is not interpreted as a whole: only two legacy keys matter to `dh`,
// and both are read, ignored and never rewritten.
type ProjectCheck struct {
	// LegacyLanguage is true when the file still has the `language:` key from before 0.42.0.
	LegacyLanguage bool
	// LegacyCodeLanguage is true when `conventions` still has the `code_language` key from before 0.69.0 (commits and code comments are always English now, ADR-011).
	LegacyCodeLanguage bool
}

var (
	topKeyRe   = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_-]*)[ \t]*:(.*)$`)
	codeLangRe = regexp.MustCompile(`^[ \t]+code_language[ \t]*:`)
)

// ReadProjectCheck reads <dir>/project.yaml. A missing file is not an error (zero result). It reads line by line and only looks at the top-level keys `language` and
// `conventions`, so a project.yaml with any other content (lists, maps, comments) never fails here.
func ReadProjectCheck(path string) (ProjectCheck, error) {
	var out ProjectCheck
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxConfigBytes {
		return out, fmt.Errorf("%s não é um arquivo comum de até %d bytes", path, maxConfigBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	inConventions := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if t := strings.TrimSpace(line); t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			m := topKeyRe.FindStringSubmatch(line)
			inConventions = m != nil && m[1] == "conventions"
			out.LegacyLanguage = out.LegacyLanguage || (m != nil && m[1] == "language")
			continue
		}
		out.LegacyCodeLanguage = out.LegacyCodeLanguage || (inConventions && codeLangRe.MatchString(line))
	}
	return out, nil
}

// HasLegacyDashboard says whether the text of a config.yaml has the top-level `dashboard:` block (dashboard.sprites) from before 0.56.0.
func HasLegacyDashboard(configYAML string) bool { return hasTopKey(configYAML, "dashboard") }

// HasLegacyLanguage says whether the text of a config.yaml has the top-level `language:` key from before 0.42.0.
func HasLegacyLanguage(configYAML string) bool { return hasTopKey(configYAML, "language") }

func hasTopKey(configYAML, key string) bool {
	for _, line := range strings.Split(configYAML, "\n") {
		if m := topKeyRe.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil && m[1] == key {
			return true
		}
	}
	return false
}
