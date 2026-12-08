package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/danielmalka/dev-harness/internal/kit"
)

// agyModels translates the Claude Code model tiers to the ones the agy agent loader accepts.
var agyModels = map[string]string{"sonnet": "inherit", "opus": "inherit", "haiku": "flash"}

// agyTools translates Claude Code tool names to agy ones. Tools without an entry (Skill, Grep,
// Glob, WebFetch, LSP, ToolSearch, Monitor) are dropped: agy 1.5.25 has no confirmed equivalent
// (real test T-912), so readers only get read_file and send_message.
var agyTools = map[string]string{
	"Read":        "read_file",
	"SendMessage": "send_message",
}

// coordinatorTools is the explicit list of the coordinator: only it may list invoke_subagent, which
// is the dispatch lock of the adapter (R6, RISK-001).
var coordinatorTools = []string{
	"invoke_subagent", "run_command", "read_file", "write_file", "edit_file",
	"send_message", "update_steps", "search_web",
}

// shortDescription keeps the first sentence of a block-scalar description, dropping the
// examples: agy loads every agent description into the session prompt, so long ones do not fit.
func shortDescription(block []string) string {
	text := strings.Join(strings.Fields(strings.Join(block, " ")), " ")
	text, _, _ = strings.Cut(text, " Exemplos:")
	if i := strings.Index(text, ". "); i >= 0 {
		text = text[:i+1]
	}
	return strings.TrimSpace(text)
}

// translateAgent rewrites the description, model and tools of an agent frontmatter for agy.
func translateAgent(name string, data []byte) ([]byte, error) {
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("agente %s: frontmatter ausente", name)
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return nil, fmt.Errorf("agente %s: frontmatter sem fechamento", name)
	}
	front, body := text[4:4+end], text[4+end:]

	var lines, tools, description []string
	modelSeen, descriptionSeen := false, false
	inTools, inDescription := false, false
	for _, line := range strings.Split(front, "\n") {
		if inDescription {
			if line == "" || strings.HasPrefix(line, " ") {
				description = append(description, line)
				continue
			}
			inDescription = false
		}
		switch {
		case strings.HasPrefix(line, "description:") && line != "description: |":
			description = []string{strings.TrimPrefix(line, "description:")}
			descriptionSeen = true
			inTools = false
			lines = append(lines, "description:")
		case line == "description: |":
			inDescription, descriptionSeen = true, true
			inTools = false
			lines = append(lines, "description:")
		case strings.HasPrefix(line, "model:"):
			source := strings.TrimSpace(strings.TrimPrefix(line, "model:"))
			target, ok := agyModels[source]
			if !ok {
				return nil, fmt.Errorf("agente %s: model %q sem tradução para o agy", name, source)
			}
			lines = append(lines, "model: "+target)
			modelSeen = true
			inTools = false
		case strings.HasPrefix(line, "tools:"):
			if strings.TrimSpace(strings.TrimPrefix(line, "tools:")) != "" {
				return nil, fmt.Errorf("agente %s: tools deve ser uma lista em linhas", name)
			}
			inTools = true
		case inTools && strings.HasPrefix(line, "  - "):
			if mapped, ok := agyTools[strings.TrimSpace(strings.TrimPrefix(line, "  - "))]; ok {
				tools = append(tools, mapped)
			}
		default:
			inTools = false
			lines = append(lines, line)
		}
	}
	if !modelSeen || !descriptionSeen {
		return nil, fmt.Errorf("agente %s: model ou description ausente", name)
	}
	quoted, err := json.Marshal(shortDescription(description))
	if err != nil {
		return nil, err
	}
	for i, line := range lines {
		if line == "description:" {
			lines[i] = "description: " + string(quoted)
		}
	}
	if name == "coordinator" {
		tools = coordinatorTools
	}
	if len(tools) > 0 {
		lines = append(lines, "tools:")
		for _, tool := range tools {
			lines = append(lines, "  - "+tool)
		}
	}
	return []byte("---\n" + strings.Join(lines, "\n") + body), nil
}

// buildAntigravity stages the agy package in pkg from the same sources as the Claude Code one.
// Commands become skills (agy plugins have no commands) and agents get a translated frontmatter.
func buildAntigravity(root, pkg, version string, options Options) error {
	for _, pair := range []struct{ source, destination string }{
		{source: ".skills", destination: "skills"},
		{source: "templates", destination: "templates"},
		{source: "profiles", destination: "profiles"},
	} {
		if err := copyTree(filepath.Join(root, pair.source), filepath.Join(pkg, pair.destination)); err != nil {
			return err
		}
	}
	commands, err := filepath.Glob(filepath.Join(root, ".commands", "*.md"))
	if err != nil {
		return err
	}
	for _, command := range commands {
		name := strings.TrimSuffix(filepath.Base(command), ".md")
		target := filepath.Join(pkg, "skills", name, "SKILL.md")
		if isRegular(target) {
			return fmt.Errorf("o comando %s colide com a skill de mesmo nome", name)
		}
		data, err := os.ReadFile(command)
		if err != nil {
			return err
		}
		if err := writeFile(target, data, 0o644); err != nil {
			return err
		}
	}
	agents, err := filepath.Glob(filepath.Join(root, ".agents", "*.md"))
	if err != nil {
		return err
	}
	for _, agent := range agents {
		data, err := os.ReadFile(agent)
		if err != nil {
			return err
		}
		translated, err := translateAgent(strings.TrimSuffix(filepath.Base(agent), ".md"), data)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(pkg, "agents", filepath.Base(agent)), translated, 0o644); err != nil {
			return err
		}
	}

	plugin, err := json.MarshalIndent(map[string]any{
		"name":        "dev-harness",
		"version":     version,
		"description": "Kit portátil de desenvolvimento assistido por IA: coordenador mais agentes especialistas, skills e comandos de trabalho, com entrega autorizada pelo dono.",
		"author":      map[string]string{"name": "malka"},
		"license":     "MIT",
		"keywords":    []string{"development", "agents", "coordinator", "qa", "review"},
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(pkg, "plugin.json"), append(plugin, '\n'), 0o644); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(pkg, "GENERATED.txt"), []byte("Generated by dh build. Do not edit. Change canonical sources and rebuild.\n"), 0o644); err != nil {
		return err
	}

	contentSHA, err := packageDigest(pkg)
	if err != nil {
		return err
	}
	data := manifest{
		Name:       "dev-harness",
		Version:    version,
		License:    "MIT",
		Generated:  true,
		ContentSHA: contentSHA,
		Source:     "dh build",
		Runtime: runtimeInfo{
			Primary:        "antigravity",
			Load:           "cp -r dist/antigravity/dev-harness <projeto>/.agents/plugins/dev-harness && agy --agent coordinator --model gemini-pro-orchestrator-neon",
			MinimumVersion: "1.5.25", // measured with agy plugin validate (T-910)
		},
		Inventory: inventory{
			Agents:    names(filepath.Join(pkg, "agents"), "*.md"),
			Commands:  names(filepath.Join(root, ".commands"), "*.md"),
			Skills:    skillNames(filepath.Join(root, ".skills")),
			Profiles:  names(filepath.Join(pkg, "profiles"), "*.yaml"),
			Templates: templateNames(filepath.Join(pkg, "templates")),
		},
		Binaries: []binaryManifest{},
	}
	data.GeneratedAt = stableGeneratedAt(data, root, filepath.Join(antigravityOutput(root, options), "harness-manifest.json"))
	manifestBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(pkg, "harness-manifest.json"), append(manifestBytes, '\n'), 0o644); err != nil {
		return err
	}

	// agents/ is translated and commands/ became skills, so only the plain copies are compared.
	for _, pair := range []struct{ source, destination string }{{"templates", "templates"}, {"profiles", "profiles"}} {
		if err := compareTrees(filepath.Join(root, pair.source), filepath.Join(pkg, pair.destination)); err != nil {
			return fmt.Errorf("cópia divergente: %s -> %s: %w", pair.source, pair.destination, err)
		}
	}
	if err := compareCopiedTree(filepath.Join(root, ".skills"), filepath.Join(pkg, "skills")); err != nil {
		return fmt.Errorf("cópia divergente: .skills -> skills: %w", err)
	}
	report, err := kit.Validate(pkg, kit.Options{SkipMinimumCounts: options.SkipMinimumCounts})
	if err != nil {
		return err
	}
	if !report.Passed() {
		return fmt.Errorf("a validação do pacote antigravity falhou: %s", strings.Join(report.Errors, "; "))
	}
	return nil
}

// antigravityOutput is dist/antigravity/dev-harness for the default Output; a custom Output gets
// "<Output>-antigravity" beside it, so tests never write to the real dist/.
func antigravityOutput(root string, options Options) string {
	if options.AntigravityOutput != "" {
		return options.AntigravityOutput
	}
	if options.Output == filepath.Join(root, "dist", "claude-code", "dev-harness") {
		return filepath.Join(root, "dist", "antigravity", "dev-harness")
	}
	return options.Output + "-antigravity"
}
