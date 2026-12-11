package harness

import (
	"path/filepath"
	"testing"
)

func TestMetricsDir(t *testing.T) {
	if got := MetricsDir("/h", "p"); got != filepath.Join("/h", "metrics", "p") {
		t.Error(got)
	}
	for _, c := range [][2]string{{"", "p"}, {"/h", ""}, {"/h", ".."}, {"/h", "a/b"}} {
		if MetricsDir(c[0], c[1]) != "" {
			t.Error(c)
		}
	}
}

func TestMetricsNamePrefersRegisteredThenBasename(t *testing.T) {
	cases := []struct{ registered, main, want string }{
		{"proj", "/work/other", "proj"},
		{"", "/work/other", "other"},
		{"a/b", "/work/other", "other"}, // an invalid registered name never reaches the path
		{"", "/", ""},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := MetricsName(c.registered, c.main); got != c.want {
			t.Errorf("MetricsName(%q, %q) = %q, want %q", c.registered, c.main, got, c.want)
		}
	}
}
