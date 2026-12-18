package kit

import (
	"strings"
	"testing"
)

// PRD-039 slice A (ticket PRD-039-TA): the mock, references and `Tela` line in /dh:discover.
const (
	discoverCmd   = ".commands/discover.md"
	discoverSkill = ".skills/requirements-discovery/SKILL.md"
	discoverAgent = ".agents/product-discovery.md"
	discoverPRD   = "templates/PRD.md"
	discoverAuto  = ".commands/auto.md"
)

// R2, R3, R4, R16: Tela is fixed by the owner; `sim` makes the mock mandatory with no waiver.
func TestDiscoverTelaGatesTheValidatorWithoutWaiver(t *testing.T) {
	for _, f := range []string{discoverCmd, discoverSkill} {
		needAll(t, f, lerDoRepo(t, f), "`Tela: sim | não`", "o dono fixa o valor", "o mock é obrigatório e não há dispensa", "muda `Tela` para `não`",
			"`MEMORY.md`", "`document-validator`", "opcional", "algo para olhar")
	}
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "sem ela, não despache o `document-validator`", "Com `Tela: não`")
	needAll(t, discoverSkill, lerDoRepo(t, discoverSkill), "sem ela, o `document-validator` não é despachado")
}

// The auto command always stops at the mock approval, in every decision mode.
func TestAutoAlwaysStopsForMockApproval(t *testing.T) {
	needAll(t, discoverAuto, lerDoRepo(t, discoverAuto), "Com `Tela: sim` no PRD", "em qualquer modo de decisão", "pare nessa espera",
		"não despache o `document-validator` antes dela", "só o dono muda `Tela` para `não`", "`dh link`")
}

// R5: the mock lives under <global>/mocks/<id>/, read from `dh harness-path --json`; mode none stops.
func TestDiscoverMockLivesInGlobalFolderAndNoneModeStops(t *testing.T) {
	for _, f := range []string{discoverCmd, discoverSkill} {
		needAll(t, f, lerDoRepo(t, f), "`<global>/mocks/<id>/`", "campo `global` de `dh harness-path --json`", "nunca digitado",
			"`global` vazio (modo `none`)", "`dh link` ou `/dh:setup`")
	}
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "fora do repositório", "não despache o mock", "e espere")
	needAll(t, discoverSkill, lerDoRepo(t, discoverSkill), "não despacha o mock", "e espera")
}

// R6, R7: the folder is deleted guarded, the path is logged, and the mock is never a code base.
func TestDiscoverMockDeletionIsGuardedAndLogged(t *testing.T) {
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "`aprovado` ou `cancelado`", "só quando `<global>` não é vazio", "termina em `mocks/<id>`",
		"registre o caminho apagado no `MEMORY.md`", "nunca é importado, copiado nem citado como base de código")
	needAll(t, discoverSkill, lerDoRepo(t, discoverSkill), "`aprovado` ou `cancelado`", "apaga a pasta do mock (só esse caminho exato)",
		"registra o caminho apagado no `MEMORY.md`", "nunca é importado, copiado nem citado como base de código", "cita só o que ele provou")
}

// R10 to R13: references by gh, up to 3, six fields, query on none, clone only with a named-repo ok.
func TestDiscoverReferencesAreSearchedByGhWithSixFields(t *testing.T) {
	for _, f := range []string{discoverCmd, discoverSkill} {
		needAll(t, f, lerDoRepo(t, f), "até 3 projetos abertos", "`gh search code`", "`gh api`", "sem perguntar ao dono",
			"nome, URL, licença, sha ou data lida", "comportamento aproveitado", "difere do pedido", "nenhuma referência útil",
			"referência não buscada: <motivo>", "`git fetch` de URL remota", "ok do dono", "nenhum código de referência é executado",
			"que nomeie o repositório", "capacidade que o repositório não tem")
	}
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "não há busca")
}

// R8: the three lines exist in the template, the skill output format and the agent output format.
func TestDiscoverPRDLinesInTemplateSkillAndAgent(t *testing.T) {
	for _, f := range []string{discoverPRD, discoverSkill, discoverAgent} {
		needAll(t, f, lerDoRepo(t, f), "- Tela: sim | não, com o motivo", "- Mock: ", "não se aplica", "- Referências: até 3", "nenhuma referência útil")
	}
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "`Tela:`, `Mock:` e `Referências:`", "sem apontar para ele")
}

// R9: unlimited writing only inside the mock folder; app code stays forbidden.
func TestDiscoverMockWriteIsUnlimitedOnlyInsideTheMockFolder(t *testing.T) {
	needAll(t, discoverAgent, lerDoRepo(t, discoverAgent), "só em `<global>/mocks/<id>/`", "sem teto de arquivos nem de linhas", "em nenhum outro lugar",
		"Nenhum código-fonte da aplicação", "Nunca clone, baixe tarball nem rode código de referência")
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "A única exceção é o mock descartável, escrito só em `<global>/mocks/<id>/`", "sem teto de arquivos nem de linhas e só nessa pasta")
	needAll(t, discoverSkill, lerDoRepo(t, discoverSkill), "a única exceção é o mock descartável, escrito só em `<global>/mocks/<id>/`", "sem teto de arquivos nem de linhas")
}

// R14, R15: no adapter-only tool names; `dh decidir` is an option, never required; line 3 stays description.
func TestDiscoverTextIsPortableAndKeepsDescriptionOnLine3(t *testing.T) {
	for _, f := range []string{discoverCmd, discoverSkill, discoverAgent} {
		text := lerDoRepo(t, f)
		for _, banned := range []string{"AskUserQuestion", "run_in_background", "Monitor"} {
			if strings.Contains(text, banned) {
				t.Errorf("%s must not name the adapter-only tool %q", f, banned)
			}
		}
	}
	needAll(t, discoverCmd, lerDoRepo(t, discoverCmd), "ou pelo `dh decidir`, se preferir")
	needAll(t, discoverSkill, lerDoRepo(t, discoverSkill), "ou pelo `dh decidir`, se preferir")
	lines := strings.Split(lerDoRepo(t, discoverCmd), "\n")
	if len(lines) < 3 || !strings.HasPrefix(lines[2], "description:") {
		t.Errorf("%s line 3 must start with description:", discoverCmd)
	}
}
