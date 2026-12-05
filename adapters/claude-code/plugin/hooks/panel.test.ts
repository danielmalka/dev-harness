import { expect, test } from 'claude-code/testing'
import { commandDir, commandDirs, deniesAiMention, native, resolvePath, isGateCommand, isHarnessPath, parseGateCommands, sessionsDir, taskStatus } from './panel'

test('only commit/PR text that mentions AI is denied', () => {
  expect(deniesAiMention('git commit -m "feat: x\n\nCo-Authored-By: Claude Opus"')).toBe(true)
  expect(deniesAiMention('gh pr create --body "🤖 Generated with [Claude Code]"')).toBe(true)
  expect(deniesAiMention('git commit -m "feat: add login"')).toBe(false)
  expect(deniesAiMention('grep -r "Claude Code" docs/')).toBe(false)
})

const YAML = `commands:
  test:
    value: go test ./...
    source: T05
  lint:
    value: golangci-lint run ./...
    source: T05
  run:
    value: null
    source: unknown
  fmt-check:
    value: "make fmt-check"
`

test('reads gate commands from the dh project.yaml', () => {
  expect(parseGateCommands(YAML)).toEqual(['go test ./...', 'golangci-lint run ./...', 'make fmt-check'])
})

test('recognizes generic and project gates', () => {
  expect(isGateCommand('cd x && uv run pytest -q', [])).toBe(true)
  expect(isGateCommand('make check', [])).toBe(true)
  expect(isGateCommand('./scripts/verify.sh', ['./scripts/verify.sh'])).toBe(true)
  expect(isGateCommand('git status', [])).toBe(false)
})

test('reads dh task status', () => {
  expect(taskStatus('| Status | concluída (commit a7b8977) |')).toBe('done')
  expect(taskStatus('| Status | bloqueada |')).toBe('blocked')
  expect(taskStatus('**Status: pronta para QA/revisão.**')).toBe('open')
  expect(taskStatus('**Status:** concluído.')).toBe('done')
  expect(taskStatus('sem tabela')).toBe('open')
})

test('.harness/ paths do not dirty the gate, other paths do', () => {
  expect(isHarnessPath('.harness/tasks/T-1/TASK.md')).toBe(true)
  expect(isHarnessPath('/home/u/proj/.harness/tasks/T-1/TASK.md')).toBe(true)
  expect(isHarnessPath('C:\\proj\\.harness\\x.md')).toBe(true)
  expect(isHarnessPath('src/main.go')).toBe(false)
  expect(isHarnessPath('src/.harnessrc')).toBe(false)
  expect(isHarnessPath(undefined)).toBe(false)
})

test('PRD-014 R19 isHarnessPath(p, home): absolute paths under <home>/projects/ are bookkeeping', () => {
  expect(isHarnessPath('/h/projects/x/tasks/T-1/TASK.md', '/h')).toBe(true)
  expect(isHarnessPath('C:\\h\\projects\\x\\MEMORY.md', '/C:/h')).toBe(true)
  expect(isHarnessPath('/h/projects/x/MEMORY.md', '')).toBe(false)
  expect(isHarnessPath('/h/notes.md', '/h')).toBe(false)
  expect(isHarnessPath('/hx/projects/x/a.md', '/h')).toBe(false)
  expect(isHarnessPath('projects/x/a.md', '/h')).toBe(false)
})

test('isHarnessPath normalizes first: .harness/../src/a.go is code', () => {
  expect(isHarnessPath('.harness/../src/a.go')).toBe(false)
  expect(isHarnessPath('/p/.harness/../src/a.go')).toBe(false)
  expect(isHarnessPath('/h/projects/../src/a.go', '/h')).toBe(false)
  expect(isHarnessPath('./.harness/tasks/T-1/TASK.md')).toBe(true)
})

test('resolvePath normalizes relative, dot and dot-dot segments', () => {
  expect(resolvePath('/proj', 'src/a.go')).toBe('/proj/src/a.go')
  expect(resolvePath('/proj', '/x/./y/../z')).toBe('/x/z')
  expect(resolvePath('/proj/sub', '..')).toBe('/proj')
  // Windows: the engine's C:\\ path and git's C:/ root normalize to the same form
  expect(resolvePath('C:\\proj', 'src\\a.go')).toBe('/C:/proj/src/a.go')
  expect(resolvePath('/x', 'c:/repo/b.go')).toBe('/C:/repo/b.go')
  expect(resolvePath('/', 'C:/repo')).toBe('/C:/repo')
  expect(native('/C:/repo')).toBe('C:/repo')
  expect(native('/home/u')).toBe('/home/u')
})

test('R10 sessionsDir turns the drive form back to C:/ and keeps a POSIX home', () => {
  expect(sessionsDir('/C:/Users/u/.harness')).toBe('C:/Users/u/.harness/sessions')
  expect(sessionsDir('/w/u/.harness')).toBe('/w/u/.harness/sessions')
  expect(sessionsDir('')).toBe('')
})

test('commandDir finds the directory a commit runs in', () => {
  // `at` is where the commit starts, as guardBash passes it
  const d = (c: string) => commandDir(c, '/proj', '/home/u', c.search(/\bgit\s+(-C\s+("[^"]*"|'[^']*'|\S+)\s+)?commit/))
  expect(d('git commit -m x')).toBe('/proj')
  expect(d('cd /other && git commit -m x')).toBe('/other')
  expect(d('cd sub; git add . && git commit -m x')).toBe('/proj/sub')
  expect(d('cd "/a b" && git commit')).toBe('/a b')
  expect(d('cd ~/v && git commit')).toBe('/home/u/v')
  expect(d('git -C ../o commit -m x')).toBe('/o')
  expect(d("git -C '/q r' commit")).toBe('/q r')
  // a cd after the commit does not move it
  expect(d('cd a && cd b && git commit')).toBe('/proj/a/b')
  expect(d('cd && git commit')).toBe('/home/u')
  expect(d('cd /a && git -C b commit')).toBe('/a/b')
  // `git -C` inside a quoted message is not the commit's -C
  const q = 'git commit -m "git -C /zzz commit"'
  expect(commandDir(q, '/proj', '/h', q.indexOf('git commit'))).toBe('/proj')
  const q2 = 'echo "git -C /z commit"; git -C /o commit -m x'
  expect(commandDir(q2, '/proj', '/h', q2.lastIndexOf('git -C'))).toBe('/o')
  const after = 'cd /a && git commit -m x && cd /else'
  expect(commandDir(after, '/proj', '/h', after.indexOf('git commit'))).toBe('/a')
})

test('git -C commit is a commit for the AI-mention trap', () => {
  expect(deniesAiMention('git -C /o commit -m "x\n\nCo-Authored' + '-By: Cla' + 'ude"')).toBe(true)
})

test('380 commandDirs lists the start dir and one per cd, without repeats', () => {
  expect(commandDirs('go test ./...', '/proj', '/h')).toEqual(['/proj'])
  expect(commandDirs('cd /r && ./g.sh && (cd backend && go run x)', '/ws', '/h')).toEqual(['/ws', '/r', '/r/backend'])
  expect(commandDirs('cd /a; cd /a; cd ~', '/ws', '/h')).toEqual(['/ws', '/a', '/h'])
})
