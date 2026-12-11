package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// skipTooling excludes what git, the CLI and the dh project memory write on their own.
func skipTooling(rel string, entry fs.DirEntry) bool {
	if !entry.IsDir() {
		return false
	}
	name := entry.Name()
	return name == ".git" || name == ".claude" || name == ".harness"
}

// copyFiles copies regular files only: a symlink left by a model must never pull host files into a grade.
func copyFiles(src, dst string, skip func(rel string, entry fs.DirEntry) bool) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel != "." && skip != nil && skip(filepath.ToSlash(rel), entry) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		return copyOne(path, target)
	})
}

func copyOne(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dst, raw, 0o644); err != nil {
		return err
	}
	return os.Chmod(dst, info.Mode().Perm()|0o600)
}

// changedFiles lists files added, removed or edited in workspace relative to the fixture.
func changedFiles(fixtures, workspace string) ([]string, error) {
	changed := []string{}
	compare := func(from, against string, onlyMissing bool) error {
		return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(from, path)
			if rel != "." && skipTooling(rel, entry) {
				return filepath.SkipDir
			}
			if entry.IsDir() {
				return nil
			}
			if differs(path, filepath.Join(against, rel), onlyMissing) {
				changed = append(changed, filepath.ToSlash(rel))
			}
			return nil
		})
	}
	if err := compare(workspace, fixtures, false); err != nil {
		return nil, err
	}
	if err := compare(fixtures, workspace, true); err != nil {
		return nil, err
	}
	slices.Sort(changed)
	return changed, nil
}

func differs(path, other string, onlyMissing bool) bool {
	info, err := os.Lstat(other)
	if err != nil {
		return true
	}
	if onlyMissing {
		return false
	}
	self, err := os.Lstat(path)
	if err != nil || !self.Mode().IsRegular() || !info.Mode().IsRegular() {
		return true
	}
	a, errA := os.ReadFile(path)
	b, errB := os.ReadFile(other)
	return errA != nil || errB != nil || !bytes.Equal(a, b)
}

func isTestPath(rel string) bool {
	name := filepath.Base(rel)
	return strings.HasSuffix(name, "_test.go") || strings.Contains(name, ".test.")
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
