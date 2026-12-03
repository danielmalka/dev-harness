package kit

import "testing"

// Card 314 contract: the setup prepares the project with a derived verification map, short readiness
// entries and an optional proof of the test/lint/build commands. The behavior lives in prose, so this
// test pins the exact places that must agree: the writer, the readers, the MEMORY budget and the
// project instruction line.
func TestSetupPrepararContract(t *testing.T) {
	setup := ".commands/setup.md"
	onboarding := ".skills/project-onboarding/SKILL.md"
	coordinator := ".agents/coordinator.md"
	verify := ".commands/verify.md"
	qa := ".agents/qa-verifier.md"
	memory := "templates/MEMORY.md"
	agents := "AGENTS.md"

	mustContain(t, setup,
		"## 7. Como provar", "240 linhas", "no máximo 40", "derivada", "regenerada",
		"not-run", "qa-verifier", "sem instalar", "1.200 caracteres",
		"Como provar cada parte: ver REPO-MAP §7.", "mesmo sim", "não faça uma segunda pergunta",
	)
	mustContain(t, onboarding,
		"## 7. Como provar", "240 linhas", "no máximo 40", "derivada e regenerada",
		"1.200 caracteres", "qa-verifier", "Como provar cada parte: ver REPO-MAP §7.",
		"Pendências, bloqueios e próximo passo", "## Prova dos comandos",
		"consentimento **separado**", "não copie a tabela de 10 itens",
	)
	mustNotContain(t, setup, "200 linhas")
	mustNotContain(t, onboarding, "200 linhas")

	mustContain(t, coordinator,
		"o `qa-verifier` (neste, no `/dh:verify`, só a parte `## 7. Como provar`",
	)
	mustContain(t, verify, "o caminho do `<harness dir>/REPO-MAP.md`", "`## 7. Como provar`")
	mustContain(t, qa,
		"parte `## 7. Como provar`", "`test`, `lint` e `build`", "não escreva teste",
		"`passed/failed/not-run`",
	)
	mustContain(t, memory, "Preparo para agentes", "1.200 caracteres", "não copie a tabela de 10 itens")
	mustContain(t, agents,
		"até 240 linhas", "`## 7. Como provar`", "Como provar cada parte: ver REPO-MAP §7.",
	)
}
