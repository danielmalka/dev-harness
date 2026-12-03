package kit

import (
	"regexp"
	"strings"
	"testing"
)

// PRD-017 rule tests on the doc-template-html skill (R4, R7, R14). Moved from the removed
// internal/dashboard (card 313, 0.56.0): they test kit content, not the dashboard.
const pdocsSkill = ".skills/doc-template-html/"

var (
	pdocsSectionIDs = []string{"motivacao", "como-rodar", "planejado-desenvolvido", "changelog", "diagrama-macro", "dominios", "referencias"}
	mermaidPin      = regexp.MustCompile(`mermaid@[0-9]+\.[0-9]+\.[0-9]+/`)
)

func TestPdocsSkeletonsAndModelSections(t *testing.T) {
	for _, f := range []string{pdocsSkill + "assets/skeletons/projeto.html", pdocsSkill + "assets/projeto-modelo.html"} {
		var got []string
		for _, m := range regexp.MustCompile(`<h2[^>]*\sid="([^"]+)"`).FindAllStringSubmatch(lerDoRepo(t, f), -1) {
			got = append(got, m[1])
		}
		if strings.Join(got, ",") != strings.Join(pdocsSectionIDs, ",") {
			t.Errorf("%s h2 ids: %v", f, got)
		}
	}
	model := lerDoRepo(t, pdocsSkill+"assets/projeto-modelo.html")
	seg := model[strings.Index(model, `id="diagrama-macro"`):]
	if j := strings.Index(seg[10:], "<h2"); j > 0 {
		seg = seg[:j+10]
	}
	if !strings.Contains(seg, `<pre class="mermaid">`) {
		t.Error("projeto-modelo.html: no mermaid block in diagrama-macro")
	}
	if tag := regexp.MustCompile(`<script[^>]*mermaid[^>]*>`).FindString(model) + mermaidPin.FindString(model); !mermaidPin.MatchString(tag) {
		t.Errorf("projeto-modelo.html script tag: %q", tag)
	}
}

func TestMermaidPinnedOnceAndFallback(t *testing.T) {
	pin := mermaidPin.FindAllString(lerDoRepo(t, pdocsSkill+"scripts/stamp.sh"), -1)
	if len(pin) != 1 {
		t.Fatalf("stamp.sh pins: %v", pin)
	}
	if !strings.Contains(lerDoRepo(t, pdocsSkill+"assets/projeto-modelo.html"), pin[0]) {
		t.Errorf("projeto-modelo.html lacks %s", pin[0])
	}
	if regexp.MustCompile(`mermaid@[0-9]`).MatchString(lerDoRepo(t, pdocsSkill+"references/types.md")) {
		t.Error("types.md repeats the version")
	}
	css := lerDoRepo(t, pdocsSkill+"assets/shell.css")
	i := strings.Index(css, "pre.mermaid")
	if i < 0 {
		t.Fatal("no pre.mermaid rule")
	}
	rule := css[i:]
	rule = rule[:strings.Index(rule, "}")]
	for _, hide := range []string{"display:none", "display: none", "visibility:hidden", "visibility: hidden"} {
		if strings.Contains(rule, hide) {
			t.Errorf("pre.mermaid hides the fallback: %s", rule)
		}
	}
}

func TestOneCDNRuleNamesMermaidAndGoogleFonts(t *testing.T) {
	for _, f := range []string{"AGENTS.md", pdocsSkill + "SKILL.md", pdocsSkill + "references/types.md"} {
		s := lerDoRepo(t, f)
		if regexp.MustCompile(`(?i)única exceção|only CDN exception`).MatchString(s) {
			t.Errorf("%s keeps the old single-exception phrase", f)
		}
		if !strings.Contains(s, "Mermaid") || !strings.Contains(s, "Google Fonts") {
			t.Errorf("%s does not name Mermaid and Google Fonts", f)
		}
	}
}
