package kit

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// PRD-040 task TB: file classes in the /dh:setup report and the DECISIONS.md cleanup.
const setupFile = ".commands/setup.md"

// sugeridoList returns the "Sugerido para o git" list of setup.md: from its label up to the sentence that bars items from it.
func sugeridoList(t *testing.T) string {
	t.Helper()
	_, rest, ok := strings.Cut(lerDoRepo(t, setupFile), `"Sugerido para o git" (`)
	if !ok {
		t.Fatal(setupFile + " lost the \"Sugerido para o git\" list")
	}
	list, _, ok := strings.Cut(rest, "Prompt do dono")
	if !ok {
		t.Fatal(setupFile + " lost the sentence that bars owner prompt, binary path and mock from the list")
	}
	return list
}

// R20: the three skills point to docs/adr/ and docs/decisoes/.
func TestSkillsCiteAdrAndDecisoesDirs(t *testing.T) {
	for _, f := range []string{".skills/document-review/SKILL.md", ".skills/code-review/SKILL.md", ".skills/regression-testing/SKILL.md"} {
		needAll(t, f, lerDoRepo(t, f), "docs/adr/", "docs/decisoes/")
	}
}

// R19 + R20: no old DECISIONS.md mention in the kit sources and docs, and no templates/DECISIONS.md.
func TestNoDecisionsMdLeftoverAndNoTemplate(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "templates", "DECISIONS.md")); !os.IsNotExist(err) {
		t.Fatalf("templates/DECISIONS.md must not exist (err=%v)", err)
	}
	root := filepath.Join("..", "..")
	var files []string
	for _, d := range []string{".skills", ".commands", ".agents", "templates"} {
		filepath.WalkDir(filepath.Join(root, d), func(p string, e os.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				files = append(files, p)
			}
			return nil
		})
	}
	docs := filepath.Join(root, "docs")
	filepath.WalkDir(docs, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if rel, _ := filepath.Rel(docs, p); rel == "prd" || rel == "adr" {
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(p); ext == ".md" || ext == ".html" {
			files = append(files, p)
		}
		return nil
	})
	if len(files) == 0 {
		t.Fatal("scan found no files")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "DECISIONS.md") {
			t.Errorf("%s still mentions DECISIONS.md", f)
		}
	}
}

// R13: the report lists both classes and the Coordinator does not touch .gitignore beyond .worktrees/.
func TestSetupReportListsBothClassesAndLeavesGitignore(t *testing.T) {
	needAll(t, setupFile, lerDoRepo(t, setupFile), "Sempre globais", "Sugerido para o git", "`.gitignore`", "`.worktrees/`", "não edita o `.gitignore` além da linha `.worktrees/`")
}

// Acceptance 2: the repo mode reminds the owner about additionalDirectories.
func TestSetupRepoModeRemindsAdditionalDirectories(t *testing.T) {
	needAll(t, setupFile, lerDoRepo(t, setupFile), "`additionalDirectories`", "`~/.harness`", "modo `repo`")
}

// R12: the "sugerido" list never carries local.yaml, the owner prompt, a binary path or a mock.
func TestSugeridoListExcludesLocalPromptBinaryMock(t *testing.T) {
	list := strings.ToLower(sugeridoList(t))
	needAll(t, setupFile+" (sugerido)", list, "`project.yaml`", "`risks.md`", "`facts.md`")
	for _, bad := range []string{"local.yaml", "prompt", "binário", "mock"} {
		if strings.Contains(list, bad) {
			t.Errorf("sugerido list cites %q", bad)
		}
	}
	needAll(t, setupFile, lerDoRepo(t, setupFile), "Prompt do dono, caminho de binário e mock nunca entram na lista")
}

// R14: only the Coordinator writes the four memory files.
func TestSetupKeepsCoordinatorOnlyWriterRule(t *testing.T) {
	needAll(t, setupFile, lerDoRepo(t, setupFile), "Só o Coordenador escreve `MEMORY.md`, `EPOCHAL.md` e `RISKS.md`", "`FACTS.md` só o Coordenador grava")
}

// B3: README and tutorial describe the reminder and both lists.
func TestReadmeAndTutorialDescribeReminderAndLists(t *testing.T) {
	needAll(t, "README.md", lerDoRepo(t, "README.md"), "sempre globais", "sugerido para o git", "additionalDirectories")
	needAll(t, "docs/tutorial.html", lerDoRepo(t, "docs/tutorial.html"), "sempre globais", "sugerido para o git", "additionalDirectories")
}

// PRD-040 task TC: local.yaml lives in the global folder; the repo-mode copy is only a fallback.
const (
	externalClisSkill = ".skills/external-clis/SKILL.md"
	coordenadorRef    = ".skills/external-clis/references/coordenador.md"
)

var oldLocalPathRe = regexp.MustCompile("`?(<repo>/)?(\\.harness|<harness dir>)/local\\.yaml")

// localYamlLines returns "file:line" -> text for every line of the kit sources that cites local.yaml.
func localYamlLines(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..")
	out := map[string]string{}
	for _, d := range []string{".agents", ".skills", ".commands"} {
		filepath.WalkDir(filepath.Join(root, d), func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			for i, l := range strings.Split(string(b), "\n") {
				if strings.Contains(l, "local.yaml") {
					out[fmt.Sprintf("%s:%d", filepath.ToSlash(p), i+1)] = l
				}
			}
			return nil
		})
	}
	if len(out) == 0 {
		t.Fatal("scan found no local.yaml citation")
	}
	return out
}

// Flow 1 (R15a): a line that names the old path also names the global field, the fallback or "antigo".
func TestLocalYamlOldPathLinesNameGlobalOrFallback(t *testing.T) {
	for k, l := range localYamlLines(t) {
		if !oldLocalPathRe.MatchString(l) {
			continue
		}
		low := strings.ToLower(l)
		if !strings.Contains(l, "global") && !strings.Contains(low, "recuo") && !strings.Contains(low, "antigo") {
			t.Errorf("%s names the old local.yaml path without `global`, \"recuo\" or \"antigo\"", k)
		}
	}
}

// Flow 2 (R15a): the build command and the Coordinator reference take the path from the global field of harness-path.
func TestLocalYamlReadersCiteHarnessPathGlobal(t *testing.T) {
	for _, f := range []string{externalClisSkill, coordenadorRef, ".commands/build.md"} {
		needAll(t, f, lerDoRepo(t, f), "dh harness-path --json", "`global`")
	}
}

// coordenadorLocalPara returns the Coordinator paragraph about local.yaml.
func coordenadorLocalPara(t *testing.T) string {
	t.Helper()
	for _, l := range strings.Split(lerDoRepo(t, coordenadorRef), "\n") {
		if strings.Contains(l, "Só você escreve o `local.yaml`") {
			return l
		}
	}
	t.Fatal(coordenadorRef + " lost the local.yaml paragraph")
	return ""
}

// Flow 3 (R16): the copy is cp without overwrite plus cmp, and the origin stays.
func TestLocalYamlCopyIsCpCmpAndKeepsOrigin(t *testing.T) {
	p := coordenadorLocalPara(t)
	needAll(t, coordenadorRef, p, "`cp -n ", "`cmp ", "a origem fica", "só se o dono aceitar")
	if regexp.MustCompile(`\b(mv|rm)\b`).MatchString(p) {
		t.Error("the local.yaml copy text must not use mv or rm")
	}
}

// Flow 4 (R17, C2): the fallback warns once in one line with the new path and still reads the old file.
func TestLocalYamlFallbackWarnsOnceAndReadsOldFile(t *testing.T) {
	needAll(t, coordenadorRef, coordenadorLocalPara(t), "Recuo (R17)", "só `<harness dir>/local.yaml` existe", "leia-o e avise o dono uma vez, em uma linha", "o novo (", "não apague nem mova")
}

// Flow 5 (R18): a missing global folder is created with mode 700 and a warning; harness-path never creates it.
func TestLocalYamlGlobalFolderCreatedWith700(t *testing.T) {
	needAll(t, coordenadorRef, coordenadorLocalPara(t), "Gravação (R18)", "mkdir -m 700", "avise numa linha", "`dh harness-path` nunca a cria")
}

// Flow 6 (R11): no line tells the Coordinator to write local.yaml under the repo's .harness/.
func TestNoLineWritesLocalYamlInsideRepoHarness(t *testing.T) {
	write := regexp.MustCompile(`(?i)\b(grav\w+|escrev\w+|escrit\w+|escreva)\b`)
	for k, l := range localYamlLines(t) {
		if oldLocalPathRe.MatchString(l) && write.MatchString(l) && !strings.Contains(l, "nunca") && !strings.Contains(l, "não") {
			t.Errorf("%s may tell the Coordinator to write local.yaml in the repo's harness dir", k)
		}
	}
	needAll(t, coordenadorRef, coordenadorLocalPara(t), "Grave sempre em `<global>/local.yaml`, nunca no arquivo antigo")
}

// R18 + R16: the folder is created (mode 700) before the first cp -n, and every path in mkdir/cp/cmp is quoted.
func TestLocalYamlMkdirBeforeCpAndPathsQuoted(t *testing.T) {
	p := coordenadorLocalPara(t)
	mk, cp := strings.Index(p, "mkdir -m 700"), strings.Index(p, "cp -n")
	if mk < 0 || cp < 0 || mk > cp {
		t.Errorf("mkdir -m 700 (at %d) must come before cp -n (at %d)", mk, cp)
	}
	needAll(t, coordenadorRef, p, "mkdir -m 700 \"<global>\"", "cp -n \"<origem>\" \"<global>/local.yaml\"", "cmp \"<origem>\" \"<global>/local.yaml\"", "status de saída de `mkdir`, `cp` e `cmp`")
}

// The delegate only reads, at the path the Coordinator passes in the dispatch.
func TestLocalYamlDelegateOnlyReadsAtDispatchPath(t *testing.T) {
	needAll(t, coordenadorRef, coordenadorLocalPara(t), "Só você escreve", "passe o caminho `<global>/local.yaml`", "o delegado só lê")
	needAll(t, externalClisSkill, lerDoRepo(t, externalClisSkill), "O Coordenador é o único que escreve", "o delegado só lê, no caminho do despacho")
}
