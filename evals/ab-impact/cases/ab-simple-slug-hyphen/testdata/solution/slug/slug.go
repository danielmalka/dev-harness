// Package slug turns titles into URL slugs.
package slug

import "strings"

// Make lowercases a title and joins its words with single hyphens: "Fim de Ano" is "fim-de-ano".
// Punctuation or spaces at either end leave no hyphen behind.
func Make(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
