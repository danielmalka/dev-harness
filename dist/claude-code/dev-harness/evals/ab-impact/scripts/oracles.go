package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// oraclesFile maps each case to the hash of everything that decides its grade. A source round may be reused only where the hash is unchanged.
const oraclesFile = "oracles.json"

// oracleHash hashes every file of the case (fixtures, graders, hidden tests, prompt) by relative path and content; WalkDir is lexical, so it is stable.
func oracleHash(caseDir string) (string, error) {
	digest := sha256.New()
	err := filepath.WalkDir(caseDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(caseDir, path)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		fmt.Fprintf(digest, "%s\x00%d\x00", filepath.ToSlash(rel), len(raw))
		digest.Write(raw)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("oracle hash of %s: %w", caseDir, err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func caseOracles(casesDir string, names []string) (map[string]string, error) {
	hashes := map[string]string{}
	for _, name := range names {
		hash, err := oracleHash(filepath.Join(casesDir, name))
		if err != nil {
			return nil, err
		}
		hashes[name] = hash
	}
	return hashes, nil
}

func readOracles(sourceDir string) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Join(sourceDir, oraclesFile))
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("-reuse-from %s has no %s: that round predates the hashes; with a checkout at the tag that produced it, run `scripts oracles -repo <checkout> -out %s`", sourceDir, oraclesFile, sourceDir)
	}
	hashes := map[string]string{}
	if err == nil {
		err = json.Unmarshal(raw, &hashes)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(sourceDir, oraclesFile), err)
	}
	return hashes, nil
}

// writeOracles records the hashes of names in dir, keeping what an earlier (resumed) run already wrote.
func writeOracles(dir, casesDir string, names []string) error {
	hashes, err := caseOracles(casesDir, names)
	if err != nil {
		return err
	}
	if previous, err := readOracles(dir); err == nil {
		for name, hash := range previous {
			hashes[name] = hash
		}
	}
	raw, err := json.MarshalIndent(hashes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, oraclesFile), raw, 0o644)
}

// reusableCases returns the cases whose oracle in the source equals the current one. A case the source never ran is simply not reusable;
// one whose hash differs is also reported in changed, because a stale result must never pass for a fresh one.
func reusableCases(casesDir string, names []string, sourceDir string) (reusable map[string]bool, changed []string, err error) {
	if info, statErr := os.Stat(sourceDir); statErr != nil || !info.IsDir() {
		return nil, nil, fmt.Errorf("-reuse-from %s: directory not found", sourceDir)
	}
	source, err := readOracles(sourceDir)
	if err != nil {
		return nil, nil, err
	}
	current, err := caseOracles(casesDir, names)
	if err != nil {
		return nil, nil, err
	}
	reusable = map[string]bool{}
	for _, name := range names {
		switch hash, known := source[name]; {
		case !known:
		case hash == current[name]:
			reusable[name] = true
		default:
			changed = append(changed, name)
		}
	}
	slices.Sort(changed)
	return reusable, changed, nil
}

// backfillOracles is the `oracles` subcommand: it writes oracles.json of a source made before the runner recorded it.
func backfillOracles(o abOptions) error {
	if o.out == "" {
		return fmt.Errorf("oracles needs -out <source result directory>")
	}
	entries, err := os.ReadDir(o.casesDir())
	if err != nil {
		return err
	}
	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return writeOracles(o.out, o.casesDir(), names)
}
