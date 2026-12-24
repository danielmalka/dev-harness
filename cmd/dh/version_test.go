package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"version"}, strings.NewReader(""), &out, &errOut); code != 0 || out.String() != "2.4.0\n" || errOut.Len() != 0 {
		t.Errorf("version: code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"version", "extra"}, strings.NewReader(""), &out, &errOut); code != 1 || out.Len() != 0 || errOut.String() != "uso: dh version\n" {
		t.Errorf("version extra: code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
}
