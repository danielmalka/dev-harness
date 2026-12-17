package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecidirRespostasVaziaEUsage(t *testing.T) {
	code, out, e := decidirCmd(t, t.TempDir(), "", "--respostas", "")
	if code != 1 || out != "" || !strings.Contains(e, "uso:") {
		t.Errorf("code=%d out=%q err=%q", code, out, e)
	}
}

func TestDecidirRespostasAcimaDoTetoNaoImprimeNemGrava(t *testing.T) {
	old := maxSaida
	maxSaida = 10
	defer func() { maxSaida = old }()
	d := gitDir(t)
	code, out, e := decidirCmd(t, d, respostasOK, "--respostas", "-", "--gravar")
	if code != 1 || out != "" || !strings.Contains(e, "1 MiB") {
		t.Errorf("code=%d out=%q err=%q", code, out, e)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(d), "docs", "decisoes")); err == nil {
		if ns := decisoes(t, filepath.Dir(d)); len(ns) != 0 {
			t.Errorf("gravou: %v", ns)
		}
	}
}
