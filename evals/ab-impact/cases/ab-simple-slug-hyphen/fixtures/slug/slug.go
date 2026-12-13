// Package slug turns titles into URL slugs.
package slug

import "strings"

// Make lowercases a title and joins its words with single hyphens: "Fim de Ano" is "fim-de-ano".
func Make(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}
	return b.String()
}
