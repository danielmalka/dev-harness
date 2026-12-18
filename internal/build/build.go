package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/danielmalka/dev-harness/internal/kit"
)

const defaultVersion = "1.19.0"

// Version is the kit version this dh was built from; `dh pacote-cego conferir` prints it.
const Version = defaultVersion

type Target struct {
	OS   string
	Arch string
}

var DefaultTargets = []Target{
	{OS: "linux", Arch: "amd64"},
	{OS: "linux", Arch: "arm64"},
	{OS: "darwin", Arch: "amd64"},
	{OS: "darwin", Arch: "arm64"},
	{OS: "windows", Arch: "amd64"},
}

type Options struct {
	Output             string
	AntigravityOutput  string // default: see antigravityOutput
	Targets            []Target
	NoBinaries         bool
	SkipMinimumCounts  bool
	UpdateRootManifest bool
}

type binaryManifest struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type manifest struct {
	Name        string           `json:"name"`
	Version     string           `json:"version"`
	License     string           `json:"license"`
	Generated   bool             `json:"generated"`
	GeneratedAt string           `json:"generated_at"`
	ContentSHA  string           `json:"content_sha256"`
	Source      string           `json:"source"`
	Runtime     runtimeInfo      `json:"runtime"`
	Inventory   inventory        `json:"inventory"`
	Binaries    []binaryManifest `json:"binaries"`
}

type runtimeInfo struct {
	Primary        string `json:"primary"`
	Load           string `json:"load"`
	CommandPrefix  string `json:"command_prefix"`
	MinimumVersion string `json:"minimum_version"`
}

type inventory struct {
	Agents    []string `json:"agents"`
	Commands  []string `json:"commands"`
	Skills    []string `json:"skills"`
	Profiles  []string `json:"profiles"`
	Templates []string `json:"templates"`
}

// Build stages and validates the Claude Code and agy packages before replacing their outputs.
func Build(root string, options Options, out io.Writer) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if options.Output == "" {
		options.Output = filepath.Join(root, "dist", "claude-code", "dev-harness")
	}
	if !filepath.IsAbs(options.Output) {
		options.Output, err = filepath.Abs(options.Output)
		if err != nil {
			return err
		}
	}
	targets := options.Targets
	if len(targets) == 0 {
		targets = append([]Target(nil), DefaultTargets...)
	}
	if err := validateTargets(targets); err != nil {
		return err
	}

	if options.AntigravityOutput != "" && !filepath.IsAbs(options.AntigravityOutput) {
		if options.AntigravityOutput, err = filepath.Abs(options.AntigravityOutput); err != nil {
			return err
		}
	}
	if overlaps(options.Output, antigravityOutput(root, options)) {
		return errors.New("a saída do pacote antigravity não pode ser igual à do pacote Claude Code nem ficar dentro dela (ou ela dentro da outra)")
	}

	sourceReport, err := kit.Validate(root, kit.Options{
		SourceOnly:        true,
		SkipMinimumCounts: options.SkipMinimumCounts,
	})
	if err != nil {
		return err
	}
	if !sourceReport.Passed() {
		return fmt.Errorf("a validação das fontes falhou: %s", strings.Join(sourceReport.Errors, "; "))
	}

	parent := filepath.Dir(options.Output)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".dev-harness-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	pkg := filepath.Join(stage, "dev-harness")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		return err
	}

	for _, pair := range []struct{ source, destination string }{
		{source: ".agents", destination: "agents"},
		{source: ".skills", destination: "skills"},
		{source: ".commands", destination: "commands"},
		{source: "templates", destination: "templates"},
		{source: "profiles", destination: "profiles"},
	} {
		if err := copyTree(filepath.Join(root, pair.source), filepath.Join(pkg, pair.destination)); err != nil {
			return err
		}
	}
	pluginSource := filepath.Join(root, "adapters", "claude-code", "plugin")
	if err := copyTree(pluginSource, pkg); err != nil {
		return err
	}
	evalsSource := filepath.Join(root, "evals")
	if isDir(evalsSource) {
		if err := copyTreeSkipping(evalsSource, filepath.Join(pkg, "evals"), evalsSkip); err != nil {
			return err
		}
	}

	if !options.NoBinaries {
		for _, target := range targets {
			if err := buildBinary(root, pkg, target); err != nil {
				return err
			}
		}
	}

	version := os.Getenv("DEV_HARNESS_VERSION")
	if version == "" {
		version = defaultVersion
	}
	binaries, err := binaryEntries(pkg, targets, options.NoBinaries)
	if err != nil {
		return err
	}
	contentSHA, err := packageDigest(pkg)
	if err != nil {
		return err
	}
	manifestData := manifest{
		Name:       "dev-harness",
		Version:    version,
		License:    "MIT",
		Generated:  true,
		ContentSHA: contentSHA,
		Source:     "dh build",
		Runtime: runtimeInfo{
			Primary:        "claude-code",
			Load:           "claude --plugin-dir dist/claude-code/dev-harness --agent coordinator",
			CommandPrefix:  "/dh:",
			MinimumVersion: "2.1.299", // measured in a from-scratch install, card 374 F6 (2.1.296 fails the plugin tests)
		},
		Inventory: inventoryFor(pkg),
		Binaries:  binaries,
	}
	manifestData.GeneratedAt = stableGeneratedAt(manifestData, root, filepath.Join(options.Output, "harness-manifest.json"))
	manifestBytes, err := json.MarshalIndent(manifestData, "", "  ")
	if err != nil {
		return err
	}
	manifestBytes = append(manifestBytes, '\n')
	if err := writeFile(filepath.Join(pkg, "harness-manifest.json"), manifestBytes, 0o644); err != nil {
		return err
	}
	plugin := map[string]any{
		"name":        "dh",
		"version":     version,
		"description": "Kit portátil de desenvolvimento assistido por IA: coordenador mais agentes especialistas, skills e comandos de trabalho, com entrega autorizada pelo dono.",
		"author":      map[string]string{"name": "malka"},
		"license":     "MIT",
		"keywords":    []string{"development", "agents", "coordinator", "qa", "review"},
	}
	pluginBytes, err := json.MarshalIndent(plugin, "", "  ")
	if err != nil {
		return err
	}
	pluginBytes = append(pluginBytes, '\n')
	if err := writeFile(filepath.Join(pkg, ".claude-plugin", "plugin.json"), pluginBytes, 0o644); err != nil {
		return err
	}
	generated := []byte("Generated by dh build. Do not edit. Change canonical sources and rebuild.\n")
	if err := writeFile(filepath.Join(pkg, "GENERATED.txt"), generated, 0o644); err != nil {
		return err
	}

	for _, pair := range []struct{ source, destination string }{
		{source: ".agents", destination: "agents"},
		{source: ".skills", destination: "skills"},
		{source: ".commands", destination: "commands"},
		{source: "templates", destination: "templates"},
		{source: "profiles", destination: "profiles"},
	} {
		if err := compareTrees(filepath.Join(root, pair.source), filepath.Join(pkg, pair.destination)); err != nil {
			return fmt.Errorf("cópia divergente: %s -> %s: %w", pair.source, pair.destination, err)
		}
	}
	if err := compareCopiedTree(pluginSource, pkg); err != nil {
		return fmt.Errorf("cópia divergente: adapters/claude-code/plugin -> pacote: %w", err)
	}
	if isDir(evalsSource) {
		if err := compareTreesSkipping(evalsSource, filepath.Join(pkg, "evals"), evalsSkip); err != nil {
			return fmt.Errorf("cópia divergente: evals -> evals: %w", err)
		}
	}

	packageReport, err := kit.Validate(pkg, kit.Options{SkipMinimumCounts: options.SkipMinimumCounts})
	if err != nil {
		return err
	}
	if !packageReport.Passed() {
		return fmt.Errorf("a validação do pacote falhou: %s", strings.Join(packageReport.Errors, "; "))
	}

	agyPkg := filepath.Join(stage, "antigravity", "dev-harness")
	if err := buildAntigravity(root, agyPkg, version, options); err != nil {
		return err
	}

	if options.UpdateRootManifest {
		if err := writeFile(filepath.Join(root, "harness-manifest.json"), manifestBytes, 0o644); err != nil {
			return err
		}
	}
	agyOutput := antigravityOutput(root, options)
	if err := replaceOutputs([][2]string{{pkg, options.Output}, {agyPkg, agyOutput}}); err != nil {
		return err
	}

	fmt.Fprintf(out, "manifesto     versão %s\n", version)
	fmt.Fprintf(out, "agentes       %d arquivos\n", len(manifestData.Inventory.Agents))
	fmt.Fprintf(out, "comandos      %d arquivos\n", len(manifestData.Inventory.Commands))
	fmt.Fprintf(out, "skills        %d arquivos\n", len(manifestData.Inventory.Skills))
	fmt.Fprintf(out, "perfis        %d arquivos\n", len(manifestData.Inventory.Profiles))
	fmt.Fprintf(out, "templates     %d arquivos\n", len(manifestData.Inventory.Templates))
	fmt.Fprintf(out, "binários      %d\n", len(manifestData.Binaries))
	fmt.Fprintf(out, "gravado       %s\n", options.Output)
	fmt.Fprintf(out, "gravado       %s\n", agyOutput)
	return nil
}

// replaceOutputs swaps each staged package (pair[0]) into its output (pair[1]). The old outputs are
// moved aside first and put back if any step fails, so a failure never leaves the packages in
// different versions.
func replaceOutputs(pairs [][2]string) error {
	for _, pair := range pairs {
		if err := os.MkdirAll(filepath.Dir(pair[1]), 0o755); err != nil {
			return err
		}
	}
	type moved struct{ output, backup string }
	var backups []moved
	var installed, holders []string
	rollback := func() {
		for _, output := range installed {
			os.RemoveAll(output)
		}
		for _, m := range backups {
			os.Rename(m.backup, m.output)
		}
		for _, holder := range holders {
			os.Remove(holder)
		}
	}
	for _, pair := range pairs {
		output := pair[1]
		if _, err := os.Lstat(output); err == nil {
			// A unique directory made by this run: nothing that already exists is deleted.
			holder, err := os.MkdirTemp(filepath.Dir(output), filepath.Base(output)+".dh-old-")
			if err != nil {
				rollback()
				return err
			}
			holders = append(holders, holder)
			backup := filepath.Join(holder, "previous")
			if err := os.Rename(output, backup); err != nil {
				rollback()
				return err
			}
			backups = append(backups, moved{output, backup})
		}
		if err := os.Rename(pair[0], output); err != nil {
			rollback()
			return err
		}
		installed = append(installed, output)
	}
	for _, holder := range holders {
		os.RemoveAll(holder)
	}
	return nil
}

// overlaps reports whether two output paths are equal or one is inside the other, which would
// let replacing one package delete the other.
func overlaps(a, b string) bool {
	inside := func(parent, child string) bool {
		rel, err := filepath.Rel(parent, child)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	return inside(a, b) || inside(b, a)
}

func validateTargets(targets []Target) error {
	seen := make(map[string]bool, len(targets))
	for _, target := range targets {
		if target.OS != "linux" && target.OS != "darwin" && target.OS != "windows" {
			return fmt.Errorf("sistema operacional do alvo não suportado: %s", target.OS)
		}
		if target.Arch != "amd64" && target.Arch != "arm64" {
			return fmt.Errorf("arquitetura do alvo não suportada: %s", target.Arch)
		}
		if target.OS == "windows" && target.Arch != "amd64" {
			return fmt.Errorf("alvo Windows não suportado: %s/%s", target.OS, target.Arch)
		}
		key := target.OS + "/" + target.Arch
		if seen[key] {
			return fmt.Errorf("alvo duplicado: %s", key)
		}
		seen[key] = true
	}
	return nil
}

func buildBinary(root, pkg string, target Target) error {
	platform := target.OS + "_" + target.Arch
	name := "dh"
	if target.OS == "windows" {
		name += ".exe"
	}
	output := filepath.Join(pkg, "bin", platform, name)
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	command := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid=", "-o", output, "./cmd/dh")
	command.Dir = root
	command.Env = withEnvironment(os.Environ(), map[string]string{
		"GOOS":        target.OS,
		"GOARCH":      target.Arch,
		"CGO_ENABLED": "0",
	})
	outputBytes, err := command.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(outputBytes))
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("é preciso ter o go para gerar os binários")
		}
		if message != "" {
			return fmt.Errorf("build %s/%s: %w: %s", target.OS, target.Arch, err, message)
		}
		return fmt.Errorf("build %s/%s: %w", target.OS, target.Arch, err)
	}
	return nil
}

func binaryEntries(pkg string, targets []Target, noBinaries bool) ([]binaryManifest, error) {
	if noBinaries {
		return []binaryManifest{}, nil
	}
	entries := make([]binaryManifest, 0, len(targets))
	for _, target := range targets {
		name := "dh"
		if target.OS == "windows" {
			name += ".exe"
		}
		relative := filepath.ToSlash(filepath.Join("bin", target.OS+"_"+target.Arch, name))
		path := filepath.Join(pkg, filepath.FromSlash(relative))
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		entries = append(entries, binaryManifest{
			OS:     target.OS,
			Arch:   target.Arch,
			Path:   relative,
			SHA256: hex.EncodeToString(sum[:]),
		})
	}
	return entries, nil
}

func inventoryFor(pkg string) inventory {
	return inventory{
		Agents:    names(filepath.Join(pkg, "agents"), "*.md"),
		Commands:  names(filepath.Join(pkg, "commands"), "*.md"),
		Skills:    skillNames(filepath.Join(pkg, "skills")),
		Profiles:  names(filepath.Join(pkg, "profiles"), "*.yaml"),
		Templates: templateNames(filepath.Join(pkg, "templates")),
	}
}

func names(directory, pattern string) []string {
	paths, _ := filepath.Glob(filepath.Join(directory, pattern))
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		result = append(result, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	}
	sort.Strings(result)
	return result
}

func skillNames(directory string) []string {
	entries, _ := os.ReadDir(directory)
	result := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() && isRegular(filepath.Join(directory, entry.Name(), "SKILL.md")) {
			result = append(result, entry.Name())
		}
	}
	sort.Strings(result)
	return result
}

func templateNames(directory string) []string {
	result := make([]string, 0)
	_ = filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			return nil
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		result = append(result, filepath.ToSlash(relative))
		return nil
	})
	sort.Strings(result)
	return result
}

func copyTree(source, destination string) error {
	return copyTreeSkipping(source, destination, nil)
}

// copyTreeSkipping copies source into destination like copyTree, except any
// entry (relative to source) for which skip returns true is left out; for a
// directory that means the whole subtree is left out.
func copyTreeSkipping(source, destination string, skip func(relative string, isDir bool) bool) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if relative == "." {
			return os.MkdirAll(destination, 0o755)
		}
		if entry.Name() == ".gitkeep" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if skip != nil && skip(relative, entry.IsDir()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(destination, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink não suportado: %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := writeFile(target, data, info.Mode().Perm()); err != nil {
			return err
		}
		return nil
	})
}

func compareTrees(source, destination string) error {
	return compareTreesSkipping(source, destination, nil)
}

// compareTreesSkipping compares source and destination like compareTrees,
// ignoring any entry (relative to each tree) for which skip returns true.
func compareTreesSkipping(source, destination string, skip func(relative string, isDir bool) bool) error {
	left := treeFilesSkipping(source, skip)
	right := treeFilesSkipping(destination, skip)
	for relative := range left {
		if !right[relative] {
			return fmt.Errorf("ausente %s", relative)
		}
		leftData, err := os.ReadFile(filepath.Join(source, relative))
		if err != nil {
			return err
		}
		rightData, err := os.ReadFile(filepath.Join(destination, relative))
		if err != nil {
			return err
		}
		if string(leftData) != string(rightData) {
			return fmt.Errorf("difere %s", relative)
		}
	}
	for relative := range right {
		if !left[relative] {
			return fmt.Errorf("sobra %s", relative)
		}
	}
	return nil
}

func compareCopiedTree(source, destination string) error {
	for relative := range treeFiles(source) {
		leftData, err := os.ReadFile(filepath.Join(source, relative))
		if err != nil {
			return err
		}
		rightData, err := os.ReadFile(filepath.Join(destination, relative))
		if err != nil {
			return fmt.Errorf("ausente %s", relative)
		}
		if string(leftData) != string(rightData) {
			return fmt.Errorf("difere %s", relative)
		}
	}
	return nil
}

func treeFiles(root string) map[string]bool {
	return treeFilesSkipping(root, nil)
}

func treeFilesSkipping(root string, skip func(relative string, isDir bool) bool) map[string]bool {
	files := make(map[string]bool)
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Name() == ".gitkeep" {
			return nil
		}
		relative, _ := filepath.Rel(root, path)
		if skip != nil && skip(relative, false) {
			return nil
		}
		files[relative] = true
		return nil
	})
	return files
}

// evalsSkip reports whether a path relative to evals/ should be excluded
// from the package: results/, baselines/, not-run/, and archive/ only at the first
// level of evals/ (a same-named directory nested deeper, e.g. under a case's
// fixtures/, is kept); __pycache__/ and *.pyc are excluded at any depth.
func evalsSkip(relative string, isDirEntry bool) bool {
	parts := strings.Split(filepath.ToSlash(relative), "/")
	if len(parts) > 0 {
		switch parts[0] {
		case "results", "baselines", "not-run", "archive":
			return true
		}
	}
	for _, part := range parts {
		if part == "__pycache__" {
			return true
		}
	}
	return !isDirEntry && strings.HasSuffix(relative, ".pyc")
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func writeFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, mode.Perm()); err != nil {
		return err
	}
	return os.Chmod(path, mode.Perm())
}

func isRegular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func withEnvironment(environment []string, values map[string]string) []string {
	result := make([]string, 0, len(environment)+len(values))
	for _, item := range environment {
		name, _, ok := strings.Cut(item, "=")
		if !ok || values[name] == "" {
			result = append(result, item)
		}
	}
	for name, value := range values {
		result = append(result, name+"="+value)
	}
	return result
}

// stableGeneratedAt keeps generated_at when nothing else in the manifest changed, so a rebuild
// of an unchanged tree leaves git clean. Candidates, in order: the manifest of the previous build
// (package output), the root copy on disk, and the root manifest committed at HEAD, so editing a
// source and undoing the edit goes back to the committed stamp. Without git or a commit, the HEAD
// candidate is skipped. No match falls back to the current time.
func stableGeneratedAt(next manifest, root string, outputManifest string) string {
	rootManifest := filepath.Join(root, "harness-manifest.json")
	candidates := [][]byte{}
	for _, path := range []string{outputManifest, rootManifest} {
		if data, err := os.ReadFile(path); err == nil {
			candidates = append(candidates, data)
		}
	}
	if data, err := exec.Command("git", "-C", root, "show", "HEAD:harness-manifest.json").Output(); err == nil {
		candidates = append(candidates, data)
	}
	for _, data := range candidates {
		var previous manifest
		if json.Unmarshal(data, &previous) != nil || previous.GeneratedAt == "" {
			continue
		}
		stamp := previous.GeneratedAt
		previous.GeneratedAt, next.GeneratedAt = "", ""
		if reflect.DeepEqual(previous, next) {
			return stamp
		}
	}
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}

// packageDigest hashes the relative path and content of every packaged file except bin/ (each
// binary already has its own sha256 entry) and the manifest itself, so any source edit, such as
// the text of one skill, changes the manifest. Text files hash with CRLF read as LF, so a Windows
// checkout gives the same digest; binary files (a NUL in the first 8 KB) keep their bytes.
func packageDigest(pkg string) (string, error) {
	var files []string
	err := filepath.WalkDir(pkg, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(pkg, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if relative == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if relative != "harness-manifest.json" {
			files = append(files, relative)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	hash := sha256.New()
	for _, relative := range files {
		data, err := os.ReadFile(filepath.Join(pkg, filepath.FromSlash(relative)))
		if err != nil {
			return "", err
		}
		data = normalizeLineEndings(data)
		fmt.Fprintf(hash, "%s\x00%d\x00", relative, len(data))
		hash.Write(data)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// normalizeLineEndings turns CRLF into LF in text files. A file with a NUL byte in its first
// 8 KB is binary and returned unchanged.
func normalizeLineEndings(data []byte) []byte {
	head := data
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return data
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}
