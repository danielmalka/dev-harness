package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/danielmalka/dev-harness/internal/kit"
	"github.com/danielmalka/dev-harness/internal/snapshot"
)

// subagentsCommand is the plugin's own `dh snapshot subagents`, as settings.json writes it after JSON decoding.
var subagentsCommand = regexp.MustCompile(`bin[/\\]dh(\.cmd)?"?\s+snapshot\s+subagents\b`)

// Run prints the read-only diagnosis and returns the exit status (validator and harness).
func Run(target string, out io.Writer) int {
	if target == "" {
		target = "."
	}
	targetForDisplay := absolutePath(target)

	fmt.Fprintln(out, "## Modo")
	fmt.Fprintln(out, "diagnóstico (somente leitura; cria <home> e <home>/sessions só quando faltam)")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "## Kit")
	fmt.Fprintf(out, "alvo: %s\n", targetForDisplay)
	fmt.Fprintln(out, "validador: dh validate embutido")

	report, err := kit.Validate(target, kit.Options{})
	validateStatus := 0
	if errors.Is(err, kit.ErrUnrecognizedLayout) {
		fmt.Fprintln(out, "validação do kit: não se aplica (não é um checkout do kit)")
	} else if err != nil {
		fmt.Fprintln(out, "a validação do kit falhou:", err)
		validateStatus = 1
	} else {
		kit.WriteReport(out, report)
		if !report.Passed() {
			validateStatus = 1
		}
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "## Ambiente")
	fmt.Fprintln(out, "| Camada | Checagem | Comando ou observação | Estado | Evidência |")
	fmt.Fprintln(out, "|---|---|---|---|---|")
	probe(out, "runtime", "python3", "python3", "--version")
	probe(out, "runtime", "git", "git", "--version")
	claudeFound := probe(out, "runtime", "claude", "claude", "--version")

	fmt.Fprintln(out)
	fmt.Fprintln(out, "## Harness")
	printHarness(out)

	fmt.Fprintln(out)
	fmt.Fprintln(out, "## Limites")
	fmt.Fprintln(out, "- Nada foi instalado, atualizado nem configurado.")
	fmt.Fprintln(out, "- A descoberta de comandos e agentes pelo Claude Code não foi verificada, a menos que esta sessão tenha carregado o plugin.")
	if !claudeFound {
		fmt.Fprintln(out, "- A falta do binário claude impede carregar o plugin; não impede ler a documentação.")
	}
	printRF07(out, targetForDisplay)

	if validateStatus != 0 {
		fmt.Fprintln(out, "status: reprovado (erros do validador acima)")
	} else {
		fmt.Fprintln(out, "status: aprovado")
	}
	return validateStatus
}

// probe prints one Ambiente row and reports whether the binary is on PATH (a failed version probe still counts as found).
func probe(out io.Writer, layer, check string, args ...string) bool {
	command := strings.Join(args, " ")
	path, err := exec.LookPath(args[0])
	if err != nil {
		fmt.Fprintf(out, "| %s | %s | %s | ausente | comando não encontrado |\n", layer, check, command)
		return false
	}
	result := exec.Command(path, args[1:]...)
	data, err := result.CombinedOutput()
	if err != nil {
		fmt.Fprintf(out, "| %s | %s | %s | desconhecido | a sonda falhou |\n", layer, check, command)
		return true
	}
	trimmed := strings.ReplaceAll(strings.TrimSpace(string(data)), "\n", " ")
	if len(trimmed) > 120 {
		trimmed = trimmed[:120]
	}
	fmt.Fprintf(out, "| %s | %s | %s | presente | %s |\n", layer, check, command, trimmed)
	return true
}

func printRF07(out io.Writer, target string) {
	packageRoot := target
	if !isDir(filepath.Join(packageRoot, "agents")) || !isDir(filepath.Join(packageRoot, ".claude-plugin")) {
		candidate := filepath.Join(target, "dist", "claude-code", "dev-harness")
		if isDir(filepath.Join(candidate, "agents")) && isDir(filepath.Join(candidate, ".claude-plugin")) {
			packageRoot = candidate
		} else {
			packageRoot = ""
		}
	}
	if packageRoot != "" {
		platform := runtime.GOOS + "_" + runtime.GOARCH
		binary := filepath.Join(packageRoot, "bin", platform, "dh")
		if runtime.GOOS == "windows" {
			binary += ".exe"
		}
		if isFile(binary) {
			fmt.Fprintf(out, "- binário %s: presente (%s)\n", platform, binary)
		} else {
			fmt.Fprintf(out, "- binário %s: ausente (%s)\n", platform, binary)
		}
		printHooksFile(out, filepath.Join(packageRoot, "hooks", "hooks.json"))
		printSettingsFile(out, filepath.Join(packageRoot, "settings.json"))
	}

	snapshotDir := snapshot.SnapshotDir()
	if snapshotDir == "" {
		fmt.Fprintln(out, "- pasta de snapshots: ignorada (home do harness desconhecido)")
	} else if err := probeSnapshotDir(snapshotDir); err != nil {
		fmt.Fprintf(out, "- pasta de snapshots: sem permissão de escrita (%s: %v)\n", snapshotDir, err)
	} else {
		fmt.Fprintf(out, "- pasta de snapshots: gravável (%s)\n", snapshotDir)
	}
}

// sessionMod is the plugin mod that writes the session snapshot in <home>/sessions (panel.ts, snapshotDir) since card 374 F2.
const sessionMod = "./panel.ts"

// printHooksFile checks that hooks.json declares the session mod and that the mod file is in the package.
func printHooksFile(out io.Writer, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(out, "- hooks: ausente (%s)\n", path)
		return
	}
	var hooks struct {
		Modules []string `json:"modules"`
	}
	declared := json.Unmarshal(data, &hooks) == nil && slices.Contains(hooks.Modules, sessionMod)
	switch {
	case !declared:
		fmt.Fprintf(out, "- hooks: presente, mas não declara o mod %s, que grava o instantâneo da sessão (%s)\n", sessionMod, path)
	case !isFile(filepath.Join(filepath.Dir(path), filepath.Base(sessionMod))):
		fmt.Fprintf(out, "- hooks: declara o mod %s, mas o arquivo dele falta no pacote (%s)\n", sessionMod, path)
	default:
		fmt.Fprintf(out, "- hooks: presente e declara o mod %s, que grava o instantâneo da sessão em <home>/sessions (%s)\n", sessionMod, path)
	}
}

// printSettingsFile checks that the subagentStatusLine key of settings.json runs `dh snapshot subagents`.
func printSettingsFile(out io.Writer, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(out, "- settings: ausente (%s)\n", path)
		return
	}
	var settings struct {
		SubagentStatusLine struct {
			Command string `json:"command"`
		} `json:"subagentStatusLine"`
	}
	if json.Unmarshal(data, &settings) == nil && subagentsCommand.MatchString(settings.SubagentStatusLine.Command) {
		fmt.Fprintf(out, "- settings: presente e a subagentStatusLine chama o dh snapshot subagents (%s)\n", path)
	} else {
		fmt.Fprintf(out, "- settings: presente, mas a subagentStatusLine não chama o dh snapshot subagents (%s)\n", path)
	}
}

func probeSnapshotDir(directory string) error {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, ".doctor-*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	if err := temporary.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Remove(name)
}

func absolutePath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return abs
	}
	return resolved
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
