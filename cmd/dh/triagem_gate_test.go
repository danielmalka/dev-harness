package main

import (
	"strings"
	"testing"
)

func TestGateRefusal(t *testing.T) {
	for _, c := range []struct {
		goos, line string
		refused    bool
	}{
		{"windows", "exit 0; exit 1", true},
		{"windows", `echo "a;b"`, false},
		{"windows", `^"a;b`, true},
		{"windows", "'a;b'", true},
		{"windows", "echo a^;b", false},
		{"windows", "exit 0 && exit 1", false},
		{"linux", "exit 0; exit 1", false},
		{"darwin", "exit 0; exit 1", false},
	} {
		if got := gateRefusal(c.goos, c.line); (got != "") != c.refused {
			t.Errorf("gateRefusal(%s, %q) = %q", c.goos, c.line, got)
		}
	}
}

// On a non-Windows runner there is no cmd, so an executed line would report an exec error instead.
func TestRunGateRefusesWithoutExecuting(t *testing.T) {
	code, msg := runGate("windows", "exit 0; exit 1")
	if code != 1 || !strings.Contains(msg, "`;`") || !strings.Contains(msg, "`&&`") {
		t.Errorf("code %d, message %q", code, msg)
	}
}
