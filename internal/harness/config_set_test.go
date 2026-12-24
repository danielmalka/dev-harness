package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cfgBody = "# mine\nlanguage: en\nmode: repo\ndashboard:\n  sprites: /old\nreviewers:\n  code: [claude]\nprojects:\n  \"/a\": a\n"

func cfgHome(t *testing.T, body string) (string, string) {
	home := t.TempDir()
	p := filepath.Join(home, "config.yaml")
	if body != "" {
		os.WriteFile(p, []byte(body), 0o600)
	}
	return home, p
}

func TestSetConfigValue(t *testing.T) {
	home, p := cfgHome(t, cfgBody)
	for _, c := range []struct{ k, v string }{{"mode", "global"}, {"worktree", "always"}} {
		if err := SetConfigValue(home, c.k, c.v, false); err != nil {
			t.Fatalf("%s: %v", c.k, err)
		}
	}
	got, _ := LoadConfig(home)
	if got.Mode != "global" || got.Worktree != "always" || got.Projects["/a"] != "a" {
		t.Fatalf("%+v", got)
	}
	b, _ := os.ReadFile(p)
	// unmodeled lines survive, the legacy `language` line and the legacy `dashboard:` block among them
	for _, must := range []string{"# mine\nlanguage: en\n", "dashboard:\n  sprites: /old\n", "reviewers:\n  code: [claude]\n"} {
		if !strings.Contains(string(b), must) {
			t.Errorf("unmodeled line %q lost:\n%s", must, b)
		}
	}
}

func TestSetConfigValueRefusedLeavesFileIntact(t *testing.T) {
	home, p := cfgHome(t, cfgBody)
	for _, c := range []struct{ k, v, msg string }{
		{"language", "fr", "chave desconhecida"}, {"mode", "foo", "mode inválido"},
		{"dashboard.sprites", "/tmp", "chave desconhecida"},
		{"reviewers", "x", "à mão"}, {"projects", "x", "dh link"}, {"nope", "x", "chave desconhecida"},
	} {
		for _, unset := range []bool{false, true} {
			if unset && c.k != "reviewers" && c.k != "projects" && c.k != "nope" && c.k != "language" && c.k != "dashboard.sprites" {
				continue
			}
			err := SetConfigValue(home, c.k, c.v, unset)
			if err == nil || !strings.Contains(err.Error(), c.msg) {
				t.Errorf("%s=%s unset=%v: %v", c.k, c.v, unset, err)
			}
		}
	}
	if b, _ := os.ReadFile(p); string(b) != cfgBody {
		t.Errorf("file changed:\n%s", b)
	}
	// an invalid existing file is an error, never overwritten
	bad := "mode: nope\n"
	os.WriteFile(p, []byte(bad), 0o600)
	if err := SetConfigValue(home, "worktree", "always", false); err == nil {
		t.Error("want error")
	}
	if b, _ := os.ReadFile(p); string(b) != bad {
		t.Errorf("invalid file overwritten: %s", b)
	}
}

func TestUnsetAndCreate(t *testing.T) {
	home, _ := cfgHome(t, cfgBody)
	for _, k := range ConfigKeys {
		if err := SetConfigValue(home, k, "", true); err != nil {
			t.Fatal(err)
		}
	}
	if c, _ := LoadConfig(home); c.Mode != "" || c.Worktree != "" || c.Projects["/a"] != "a" {
		t.Errorf("%+v", c)
	}
	home, _ = cfgHome(t, "") // no config.yaml yet
	if err := SetConfigValue(home, "mode", "repo", false); err != nil {
		t.Fatal(err)
	}
	if c, _ := LoadConfig(home); c.Mode != "repo" {
		t.Errorf("%+v", c)
	}
}

// ADR-011: `language` no longer exists. `dh config set|unset language <anything>` takes the same path as ANY unknown key: same message (only the key name changes),
// no special message, and the file is untouched.
func TestLanguageIsUnknownKeyLikeAnyOtherNonexistentKey(t *testing.T) {
	home, p := cfgHome(t, cfgBody)
	for _, value := range []string{"en", "pt-br", "fr", ""} {
		for _, unset := range []bool{false, true} {
			errLang := SetConfigValue(home, "language", value, unset)
			errFoo := SetConfigValue(home, "foo", value, unset)
			if errLang == nil || errFoo == nil {
				t.Fatalf("language=%q unset=%v: erros %v / %v", value, unset, errLang, errFoo)
			}
			if got, want := strings.Replace(errLang.Error(), `"language"`, `"foo"`, 1), errFoo.Error(); got != want {
				t.Errorf("language=%q unset=%v: a mensagem difere de uma chave qualquer:\n  %s\n  %s", value, unset, got, want)
			}
		}
	}
	if err := SetConfigValue(home, "language", "en", false); err == nil || err.Error() != `chave desconhecida "language" (mode, worktree, ai_mention_guard)` {
		t.Errorf("mensagem: %v", err)
	}
	if strings.Contains(strings.Join(ConfigKeys, ","), "language") {
		t.Errorf("ConfigKeys ainda lista language: %v", ConfigKeys)
	}
	if b, _ := os.ReadFile(p); string(b) != cfgBody {
		t.Errorf("o arquivo mudou:\n%s", b)
	}
}

// ADR-016: the dashboard is gone. A config.yaml written before 0.56.0 still has `dashboard:` with `sprites:`;
// it loads without error, the block is ignored and kept byte for byte on save, and HasLegacyDashboard flags it
// so `dh config` and `dh doctor` can warn.
func TestLegacyDashboardBlockIsIgnoredAndKept(t *testing.T) {
	home, p := cfgHome(t, cfgBody)
	c, err := LoadConfig(home)
	if err != nil || c.Mode != "repo" || c.Projects["/a"] != "a" {
		t.Fatalf("legacy config must still load: %+v, %v", c, err)
	}
	if !HasLegacyDashboard(cfgBody) {
		t.Error("HasLegacyDashboard must see the top-level dashboard: block")
	}
	if HasLegacyDashboard("mode: repo\nreviewers:\n  dashboard: x\n# dashboard: y\n") {
		t.Error("HasLegacyDashboard must read only a top-level key")
	}
	if err := SaveConfig(home, c); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != cfgBody {
		t.Errorf("an unchanged save must keep the legacy block:\n%s", b)
	}
	if err := SetConfigValue(home, "dashboard.sprites", "/tmp", false); err == nil || err.Error() != `chave desconhecida "dashboard.sprites" (mode, worktree, ai_mention_guard)` {
		t.Errorf("dashboard.sprites must be an unknown key: %v", err)
	}
}

func TestSetAIMentionGuard(t *testing.T) {
	home, p := cfgHome(t, cfgBody)
	read := func() string { b, _ := os.ReadFile(p); return string(b) }
	for _, v := range []string{"on", "off"} {
		if err := SetConfigValue(home, "ai_mention_guard", v, false); err != nil {
			t.Fatal(err)
		}
		if c, _ := LoadConfig(home); c.AIMentionGuard != v || c.Mode != "repo" || c.Projects["/a"] != "a" {
			t.Fatalf("%s: %+v", v, c)
		}
		if got := read(); got != cfgBody+"ai_mention_guard: "+v+"\n" {
			t.Fatalf("%s: rest of the file changed:\n%s", v, got)
		}
	}
	before := read()
	if err := SetConfigValue(home, "ai_mention_guard", "yes", false); err == nil || read() != before {
		t.Fatalf("invalid value: %v\n%s", err, read())
	}
	if err := SetConfigValue(home, "ai_mention_guard", "", true); err != nil || read() != cfgBody {
		t.Fatalf("unset: %v\n%s", err, read())
	}
}
