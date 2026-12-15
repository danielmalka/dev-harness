package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const caseYAML = `schema_version: "1.1"
name: %s
context:
  scaffold_script: scaffold.sh
`

const scaffoldScript = `#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cp -r "$here/fixtures/." .
# The runner's harness dir: the real gates of the case and a review guide with no critical path. It is in the base commit, so it is
# outside the builder's diff; the grader and the judge skip .harness.
mkdir .harness
cp "$here/harness-project.yaml" .harness/project.yaml
cp "$here/harness-review.md" .harness/REVIEW.md
git init -q
# Placeholders the CLI sandbox mounts in the working directory; they are not part of the task.
printf '%s\n' .claude/ .bash_profile .bashrc .eval-artifacts .gitconfig .gitmodules .idea .mcp.json \
  .profile .ripgreprc .vscode .zprofile .zshrc >> .git/info/exclude
git add -A
git -c user.name=fixture -c user.email=fixture@example.invalid commit -qm "initial fixture"
`

// harnessReview is the review guide of the workspace: it lists no critical path, so V5 never fires.
const harnessReview = "# Guia de revisão\n\n## Caminhos críticos\n\nNenhum.\n"

// harnessProject is the project.yaml of the workspace: the real test gate of the case, the one the grader runs on the fixture.
func harnessProject(fixtures string) string {
	gate := "go test ./..."
	if exists(filepath.Join(fixtures, "package.json")) {
		gate = "node --test"
	}
	return "commands:\n  test:\n    value: " + gate + "\nreview_guide: .harness/REVIEW.md\n"
}

// stagePlugin builds the eval-only plugin copy: coordinator as main agent and only the selected cases,
// without their hidden tests and solutions. The shipped package is never modified.
func stagePlugin(pkgDir, casesDir string, names []string, dst string) error {
	err := copyFiles(pkgDir, dst, func(rel string, _ fs.DirEntry) bool { return rel == "evals" })
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := stageCase(filepath.Join(casesDir, name), filepath.Join(dst, "ab", name), name); err != nil {
			return fmt.Errorf("stage case %s: %w", name, err)
		}
	}
	return activateCoordinator(filepath.Join(dst, "settings.json"))
}

// stageCase renames prompt.ab.md: in the source tree no file matches the CLI's case discovery.
func stageCase(src, dst, name string) error {
	if err := copyFiles(src, dst, func(rel string, _ fs.DirEntry) bool { return rel == "testdata" || rel == "prompt.ab.md" }); err != nil {
		return err
	}
	if err := copyOne(filepath.Join(src, "prompt.ab.md"), filepath.Join(dst, "prompt.md")); err != nil {
		return err
	}
	for file, text := range map[string]string{"harness-project.yaml": harnessProject(filepath.Join(src, "fixtures")), "harness-review.md": harnessReview} {
		if err := os.WriteFile(filepath.Join(dst, file), []byte(text), 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dst, "case.yaml"), fmt.Appendf(nil, caseYAML, name), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dst, "scaffold.sh"), []byte(scaffoldScript), 0o755)
}

// activateCoordinator sets the plugin's main-thread agent; it only applies where the plugin is loaded.
func activateCoordinator(path string) error {
	settings := map[string]any{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &settings); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	settings["agent"] = "dh:coordinator"
	raw, err = json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}
