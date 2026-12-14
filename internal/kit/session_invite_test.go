package kit

import (
	"strings"
	"testing"
)

// PRD-037 task A: the end-of-task invitation to a fresh session and the cheap /dh:resume path.
func needAll(t *testing.T, file, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%s must keep %q", file, w)
		}
	}
}

// R7: the invitation is a report line for verified or blocked.
func TestSessionInvitationIsAFinalReportLine(t *testing.T) {
	needAll(t, ".agents/coordinator.md", lerDoRepo(t, ".agents/coordinator.md"), "`verified` ou `blocked`", "convite", "`/dh:resume`", "nunca abre sessão")
	needAll(t, ".skills/context-handoff/SKILL.md", lerDoRepo(t, ".skills/context-handoff/SKILL.md"), "### D. Convite e retomada barata", "`verified` ou `blocked`", "sessão nova", "`/dh:resume`")
}

// R7 (flow 2b): /dh:auto does not stop because of the invitation.
func TestAutoDoesNotStopForTheInvitation(t *testing.T) {
	needAll(t, ".commands/auto.md", lerDoRepo(t, ".commands/auto.md"), "convite", "não é uma parada", "não para a cada fatia")
	needAll(t, ".agents/coordinator.md", lerDoRepo(t, ".agents/coordinator.md"), "nem faz o `/dh:auto` parar")
}

// R8: the cheap resume needs a next step in MEMORY.md that agrees with the tree; otherwise reconcile by dispatch.
func TestCheapResumeIsConditionalAndFallsBackToReconciliation(t *testing.T) {
	resume := lerDoRepo(t, ".commands/resume.md")
	needAll(t, ".commands/resume.md", resume, "Caminho barato", "nomeia um próximo passo", "concorda com a árvore", "sem despachar `repo-scout` nem `qa-verifier`", "ou a árvore diverge", "siga a reconciliação")
	needAll(t, ".skills/context-handoff/SKILL.md", lerDoRepo(t, ".skills/context-handoff/SKILL.md"), "**Barata.**", "próximo passo", "árvore concordando", "Divergiu: seção B")
}

// R10: the tutorial section describes both.
func TestTutorialLongSessionSectionDescribesInviteAndCheapResume(t *testing.T) {
	text := lerDoRepo(t, "docs/tutorial.html")
	_, section, ok := strings.Cut(text, "Sessão longa: handoff e resume")
	if !ok {
		t.Fatal("docs/tutorial.html lost the section \"Sessão longa: handoff e resume\"")
	}
	needAll(t, "docs/tutorial.html (Sessão longa)", section, "O convite", "sessão nova", "/dh:resume")
	needAll(t, "docs/tutorial.html (Sessão longa)", section, "nomeia um próximo passo", "a retomada é barata", "sem despachar")
}
