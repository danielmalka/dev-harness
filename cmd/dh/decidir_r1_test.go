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

func TestDecidirRespostasTetoContaONewlineFinal(t *testing.T) {
	_, out, _ := decidirCmd(t, t.TempDir(), respostasOK, "--respostas", "-")
	old := maxSaida
	defer func() { maxSaida = old }()
	maxSaida = len(out)
	if code, _, _ := decidirCmd(t, t.TempDir(), respostasOK, "--respostas", "-"); code != 0 {
		t.Errorf("saída de %d bytes com teto %d deveria passar: %d", len(out), maxSaida, code)
	}
	maxSaida = len(out) - 1
	if code, o, _ := decidirCmd(t, t.TempDir(), respostasOK, "--respostas", "-"); code != 1 || o != "" {
		t.Errorf("com o newline a saída passa do teto: code=%d out=%q", code, o)
	}
}
