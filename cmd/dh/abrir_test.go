package main

import (
	"reflect"
	"testing"
)

// Pure builder only: no CLI or tmux process is created (PRD-041 acceptance 8). The full suite is PRD-041-TA.
func TestComandoAbrirCLI(t *testing.T) {
	cases := []struct {
		cli, prompt, cwd string
		tmux             bool
		name             string
		args             []string
	}{
		{"claude", `a "b" $(id)`, "/p", false, "/bin/x", []string{`a "b" $(id)`}},
		{"agy", "p", "/p", false, "/bin/x", []string{"-i", "p"}},
		{"opencode", "p", "/p", false, "/bin/x", []string{"--prompt", "p"}},
		{"codex", "fim;", "/a#b", true, "tmux", []string{"new-window", "-c", "/a##b", "--", "/bin/x", `fim\;`}},
	}
	for _, c := range cases {
		name, args := comandoAbrirCLI(c.cli, "/bin/x", "", c.prompt, c.cwd, c.tmux)
		if name != c.name || !reflect.DeepEqual(args, c.args) {
			t.Errorf("%s: got %q %q, want %q %q", c.cli, name, args, c.name, c.args)
		}
	}
}
