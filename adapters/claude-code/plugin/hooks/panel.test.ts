import { expect, test } from 'claude-code/testing'
import { deniesAiMention, native, resolvePath, sessionsDir } from './panel'

test('only commit/PR text that mentions AI is denied', () => {
  expect(deniesAiMention('git commit -m "feat: x\n\nCo-Authored-By: Claude Opus"')).toBe(true)
  expect(deniesAiMention('gh pr create --body "🤖 Generated with [Claude Code]"')).toBe(true)
  expect(deniesAiMention('git commit -m "feat: add login"')).toBe(false)
  expect(deniesAiMention('grep -r "Claude Code" docs/')).toBe(false)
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

test('git -C commit is a commit for the AI-mention trap', () => {
  expect(deniesAiMention('git -C /o commit -m "x\n\nCo-Authored' + '-By: Cla' + 'ude"')).toBe(true)
})
