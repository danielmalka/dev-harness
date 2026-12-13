package blindpack

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// SessionPrefix names every private session folder of the mod; only folders with it and the marker are ever removed.
	SessionPrefix = "sessao-"
	sessionMarker = ".dh-sessao"
)

// sessionDir checks the name and tells whether the folder exists and was made by dh (it holds the marker).
func sessionDir(dir string) (abs string, made bool, err error) {
	if abs, err = filepath.Abs(dir); err != nil {
		return "", false, err
	}
	if !strings.HasPrefix(filepath.Base(abs), SessionPrefix) {
		return "", false, fmt.Errorf("a pasta da sessão precisa do prefixo %s: %s", SessionPrefix, abs)
	}
	info, err := os.Lstat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return abs, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.IsDir() || !exists(filepath.Join(abs, sessionMarker)) {
		return "", false, fmt.Errorf("a pasta existe e não foi criada pelo dh: %s", abs)
	}
	return abs, true, nil
}

// SaveRequest writes one prompt of the owner to a new private file (600) of the session folder dir, which dh creates
// private (700) outside the repo when missing, sweeping the dead session folders next to it. It returns the file path and its sha256.
func SaveRequest(repo, dir string, text []byte) (path, sum string, err error) {
	if len(bytes.TrimSpace(text)) == 0 || bytes.Contains(text, []byte(Separator)) {
		return "", "", errors.New("pedido vazio ou com a linha separadora")
	}
	dir, ok, err := sessionDir(dir)
	if err != nil {
		return "", "", err
	}
	top, err := toplevel(repo)
	if err != nil {
		return "", "", err
	}
	if inside, err := within(top, dir); err != nil || inside {
		if err == nil {
			err = fmt.Errorf("a pasta da sessão fica dentro do repo: %s", dir)
		}
		return "", "", err
	}
	if !ok {
		if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
			return "", "", err
		}
		if err := os.Mkdir(dir, 0o700); err != nil {
			return "", "", err
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			return "", "", err
		}
		if err := os.WriteFile(filepath.Join(dir, sessionMarker), nil, 0o600); err != nil {
			return "", "", err
		}
		sweepSessions(filepath.Dir(dir), time.Now()) // a new session clears the dead ones (best effort, as Start does)
	}
	f, err := os.CreateTemp(dir, "pedido-*.md") // CreateTemp opens with 0600
	if err != nil {
		return "", "", err
	}
	_, err = f.Write(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", "", err
	}
	s := sha256.Sum256(text)
	return f.Name(), hex.EncodeToString(s[:]), nil
}

// CleanSession removes the session folder dir (prompts and packs) and the session folders next to it older than MaxAge,
// and returns how many it removed. Only folders with SessionPrefix and the marker dh writes are touched.
func CleanSession(dir string, now time.Time) (int, error) {
	dir, ok, err := sessionDir(dir)
	if err != nil {
		return 0, err
	}
	n := 0
	if ok {
		if err := os.RemoveAll(dir); err != nil {
			return 0, err
		}
		n++
	}
	m, err := sweepSessions(filepath.Dir(dir), now)
	return n + m, err
}

// sweepSessions removes the session folders in parent older than MaxAge, only those with SessionPrefix and the marker.
func sweepSessions(parent string, now time.Time) (int, error) {
	n := 0
	entries, err := os.ReadDir(parent)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return n, err
	}
	for _, e := range entries {
		p := filepath.Join(parent, e.Name())
		if !e.IsDir() || !strings.HasPrefix(e.Name(), SessionPrefix) || !exists(filepath.Join(p, sessionMarker)) {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > MaxAge {
			if err := os.RemoveAll(p); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}
