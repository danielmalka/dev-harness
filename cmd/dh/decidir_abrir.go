package main

import (
	"os/exec"
	"runtime"
)

// abrirURL opens a URL in the default browser. A variable so tests can replace it; failure never fails the command (PRD-038 R26).
var abrirURL = func(url string) error {
	nome, args := comandoAbrir(runtime.GOOS, url)
	cmd := exec.Command(nome, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // some openers stay alive as long as the browser does; reap them without blocking
	return nil
}

// comandoAbrir picks the opener of the platform: xdg-open on Linux (the WSL shim included), open on macOS, the URL handler on Windows.
func comandoAbrir(goos, url string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{url}
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}
	}
	return "xdg-open", []string{url}
}
