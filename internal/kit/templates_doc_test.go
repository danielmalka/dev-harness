package kit

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

// Card 313, cut 6: docs/tutoriais/templates.md is the source people edit and templates.html is its publication,
// with the same sections and anchors (owner's decision, 2026-12-03). This test fails when the two stop saying the
// same thing: every content unit of one must appear in the other, the HTML section ids must exist as anchors in the
// Markdown, and the Mermaid diagrams must match line by line (only the classDef colors, which follow each page's
// theme, may differ).
const (
	templatesMD   = "docs/tutoriais/templates.md"
	templatesHTML = "docs/tutoriais/templates.html"
)

var (
	tplMarkdownLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	tplBlockTag     = regexp.MustCompile(`</?(?:p|li|ul|ol|tr|td|th|table|thead|tbody|div|h[1-6]|br)\b[^>]*>`)
	tplTag          = regexp.MustCompile(`<[^>]+>`)
	tplPlaceholder  = regexp.MustCompile(`<[^<>\s]*>`)
	tplSpaceBefore  = regexp.MustCompile(`\s+([.,;:)])`)
	tplSpaceAfter   = regexp.MustCompile(`\(\s+`)
	tplSpace        = regexp.MustCompile(`\s+`)
	tplMermaidMD    = regexp.MustCompile("(?s)```mermaid\n(.*?)```")
	tplMermaidHTML  = regexp.MustCompile(`(?s)<pre class="mermaid">(.*?)</pre>`)
	tplAnchorMD     = regexp.MustCompile(`<a id="([^"]+)"></a>`)
	tplSectionID    = regexp.MustCompile(`<h2 id="([^"]+)"`)
	tplHTMLUnit     = regexp.MustCompile(`(?s)<(li|p|tr|h2|h3|div class="callout[^"]*")[^>]*>(.*?)</(?:li|p|tr|h2|h3|div)>`)
)

// tplNorm reduces Markdown or HTML text to its words: markup, link targets, emphasis, code ticks and quote styles go.
func tplNorm(s string) string {
	s = tplMarkdownLink.ReplaceAllString(s, "$1")
	s = tplBlockTag.ReplaceAllString(s, " ")
	s = tplTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = tplPlaceholder.ReplaceAllString(s, "") // <data>, <n>, <id>: literal in the Markdown, escaped in the HTML
	s = strings.NewReplacer("`", "", "*", "", "|", " ", "“", `"`, "”", `"`, "\\", "", "> ", " ", "·", " ").Replace(s)
	s = tplSpace.ReplaceAllString(s, " ")
	s = tplSpaceAfter.ReplaceAllString(tplSpaceBefore.ReplaceAllString(s, "$1"), "(")
	return strings.TrimSpace(s)
}

// tplMain is the HTML between <main> and </main>, without the banner and the hero chips, which are page chrome.
func tplMain(t *testing.T) string {
	t.Helper()
	h := lerDoRepo(t, templatesHTML)
	h = h[strings.Index(h, "<main"):strings.Index(h, "</main>")]
	h = regexp.MustCompile(`(?s)<div class="banner">.*?</div>|<div class="chips">.*?</div>|<div class="strip">.*?</div>|<footer.*?</footer>`).ReplaceAllString(h, "")
	return tplMermaidHTML.ReplaceAllString(h, "")
}

// tplMarkdownUnits are the paragraphs, list items, table rows, headings and quote lines of the Markdown body.
func tplMarkdownUnits(md string) []string {
	md = tplMermaidMD.ReplaceAllString(md, "")
	var units []string
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == ">" || tplAnchorMD.MatchString(line) || strings.HasPrefix(line, "|---") || strings.HasPrefix(line, "> Este arquivo é a fonte") {
			continue
		}
		line = strings.TrimLeft(line, "#-> ")
		line = regexp.MustCompile(`^\d+\.\s|^\d+\s·\s`).ReplaceAllString(line, "")
		if n := tplNorm(line); n != "" {
			units = append(units, n)
		}
	}
	return units
}

func TestTemplatesMarkdownAndHTMLSayTheSame(t *testing.T) {
	md := lerDoRepo(t, templatesMD)
	main := tplMain(t)
	htmlText, mdText := tplNorm(main), tplNorm(tplMermaidMD.ReplaceAllString(md, ""))
	for _, unit := range tplMarkdownUnits(md) {
		if !strings.Contains(htmlText, unit) {
			t.Errorf("%s says something %s does not: %q", templatesMD, templatesHTML, unit)
		}
	}
	for _, m := range tplHTMLUnit.FindAllStringSubmatch(main, -1) {
		unit := tplNorm(regexp.MustCompile(`^\d+[a-z]?`).ReplaceAllString(tplNorm(m[2]), ""))
		if unit != "" && !strings.Contains(mdText, unit) {
			t.Errorf("%s says something %s does not: %q", templatesHTML, templatesMD, unit)
		}
	}
}

func TestTemplatesMarkdownKeepsTheHTMLAnchors(t *testing.T) {
	anchors := map[string]bool{}
	for _, m := range tplAnchorMD.FindAllStringSubmatch(lerDoRepo(t, templatesMD), -1) {
		anchors[m[1]] = true
	}
	ids := tplSectionID.FindAllStringSubmatch(lerDoRepo(t, templatesHTML), -1)
	if len(ids) == 0 {
		t.Fatal("no section ids in templates.html")
	}
	for _, m := range ids {
		if !anchors[m[1]] {
			t.Errorf("%s has no anchor for the section #%s of %s", templatesMD, m[1], templatesHTML)
		}
	}
}

func TestTemplatesDiagramsMatch(t *testing.T) {
	lines := func(block string) []string {
		var out []string
		for _, l := range strings.Split(html.UnescapeString(block), "\n") {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "classDef ") {
				out = append(out, l)
			}
		}
		return out
	}
	mdBlocks := tplMermaidMD.FindAllStringSubmatch(lerDoRepo(t, templatesMD), -1)
	htmlBlocks := tplMermaidHTML.FindAllStringSubmatch(lerDoRepo(t, templatesHTML), -1)
	if len(mdBlocks) != len(htmlBlocks) || len(mdBlocks) == 0 {
		t.Fatalf("diagrams: %d in the Markdown, %d in the HTML", len(mdBlocks), len(htmlBlocks))
	}
	for i := range mdBlocks {
		if a, b := strings.Join(lines(mdBlocks[i][1]), "\n"), strings.Join(lines(htmlBlocks[i][1]), "\n"); a != b {
			t.Errorf("diagram %d differs between %s and %s", i+1, templatesMD, templatesHTML)
		}
	}
}
