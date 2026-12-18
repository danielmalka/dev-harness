package kit

import (
	"strings"
	"testing"
)

// PRD-039 slice B (ticket PRD-039-TB): the `media_tools` key written by setup, read by doctor and discover.
const (
	mediaSetup   = ".commands/setup.md"
	mediaDoctor  = ".commands/doctor.md"
	mediaContrat = "docs/contrato.md"
	mediaExample = ".skills/external-clis/references/local.yaml.example"
)

// Acceptance 8: setup detects by command, writes only the key, never installs or runs npx.
func TestSetupDetectsMediaToolsAndWritesOnlyTheKey(t *testing.T) {
	needIn(t, mediaSetup, "## Roteamento",
		"Ferramentas de mídia (lista fechada: `hyperframes` e `remotion`)", "sem instalar nada e sem rodar `npx`",
		"`command -v hyperframes`", "`command -v remotion`", "`node_modules/.bin/remotion`",
		"Grave só a chave `media_tools` em `<global>/local.yaml`", "`media_tools:`", "`- <nome>`",
		"o `dh` não a lê", "deixe as outras chaves do arquivo intactas",
		"com o arquivo ausente, não o crie", "com o arquivo sem a chave, deixe-o intacto",
		"`<harness dir>/local.yaml` antigo", "recuo do `external-clis`")
}

// Acceptance 8: list format, legacy local.yaml fallback and conditional global dir creation, each pinned to setup's Roteamento.
func TestSetupPinsMediaToolsListFormatFallbackAndConditionalMkdir(t *testing.T) {
	needIn(t, mediaSetup, "## Roteamento",
		"a linha de topo `media_tools:` e uma linha `- <nome>` por ferramenta detectada",
		"Se só existir o `<harness dir>/local.yaml` antigo, siga antes o recuo do `external-clis` (avise e ofereça a cópia por `cp -n` e `cmp`)",
		"Só quando há algo a gravar (ferramenta detectada, ou arquivo existente a atualizar) e a pasta global está ausente, crie-a com `mkdir -m 700` e avise; sem nada a gravar, não crie a pasta.")
}

// Acceptance 8: doctor reports one line per tool, suggests setup on a difference, stays read-only.
func TestDoctorReportsMediaToolsReadOnly(t *testing.T) {
	head := section(t, mediaDoctor, "---", "\n## Papel")
	needAll(t, mediaDoctor+" frontmatter", head, "writes: nenhum (somente leitura)")
	needIn(t, mediaDoctor, "## Saída", "uma linha por ferramenta de mídia",
		"`hyperframes: presente|ausente (command -v hyperframes)`",
		"`remotion: presente|ausente (command -v remotion ou node_modules/.bin/remotion)`",
		"quando `media_tools` difere do detectado, sugira `/dh:setup`", "Não escreva arquivos.")
	needIn(t, mediaDoctor, "## Roteamento", "só leitura e sem rodar `npx`", "`command -v hyperframes`", "chave ausente é lista vazia")
}

// Acceptance 9: the offer happens only when media_tools lists a tool; empty or absent stays static HTML.
func TestDiscoverOffersMediaToolOnlyWhenListed(t *testing.T) {
	needIn(t, discoverCmd, "## Roteamento", "a chave `media_tools` de `<global>/local.yaml`",
		"se ela lista `hyperframes` ou `remotion`", "ofereça ao dono, numa linha", "ele pode ficar com o HTML estático",
		"chave vazia ou ausente, faça só o HTML estático e não mencione ferramenta de mídia")
	needIn(t, discoverSkill, "## Procedimento", "a chave `media_tools` de `<global>/local.yaml`",
		"se ela lista `hyperframes` ou `remotion`", "oferece essa ferramenta ao dono, numa linha", "ele pode ficar com o HTML estático",
		"com a chave vazia ou ausente, o mock é só HTML estático e nenhuma ferramenta de mídia é mencionada")
}

// Acceptance 9: line 3 of the discover command stays the description.
func TestDiscoverKeepsDescriptionOnLine3AfterMediaTools(t *testing.T) {
	lines := strings.Split(lerDoRepo(t, discoverCmd), "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[2], "description:") {
		t.Errorf("%s line 3 must start with description:", discoverCmd)
	}
}

// R21: the contract and the example describe the key as plain text the dh does not read.
func TestMediaToolsKeyIsDocumentedInContractAndExample(t *testing.T) {
	loc := section(t, mediaContrat, "### `local.yaml`", "\n### `config.yaml`")
	needAll(t, mediaContrat+" §3 local.yaml", loc, "| `media_tools` |", "`media_tools:`", "`- hyperframes`", "`- remotion`",
		"lida como texto, sem analisador", "o `dh` não a lê")
	if !strings.Contains(section(t, mediaContrat, "## 3. Chaves dos três YAML", "\n## 4."), "| `media_tools` |") {
		t.Errorf("%s must keep media_tools in §3", mediaContrat)
	}
	needAll(t, mediaExample, lerDoRepo(t, mediaExample), "o `dh` não a lê", "`hyperframes` e `remotion`",
		"\nmedia_tools:\n", "  - hyperframes\n", "  - remotion\n")
}
