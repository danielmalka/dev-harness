import { expect, test } from 'claude-code/testing'
import { ASK_NAV, isTesterType, navVerdict, outputPathDenied, testerWriteDenied, urlVerdict, WRITE_MSG, type Stat } from './tester-guard.ts'

// SEC-042 S1/S2. A small POSIX file system stands in for `$.fs.stat(p, { resolve: true })`: links are followed, `..` is folded after
// the link before it, and a path with a missing folder before a `..` fails like the real one. Every existing path is listed.
function fakeStat(exist: string[], links: Record<string, string> = {}) {
  return async (p: string): Promise<{ realPath?: string }> => {
    let out: string[] = []
    const todo = p.split('/').filter(Boolean)
    let missing = false, hops = 0
    while (todo.length) {
      const s = todo.shift()!
      if (s === '.') continue
      if (s === '..') { if (missing) throw new Error('ENOENT'); out.pop(); continue }
      out.push(s)
      const cur = `/${out.join('/')}`
      if (links[cur] !== undefined) {
        if (++hops > 20) throw new Error('ELOOP')
        out = []
        todo.unshift(...links[cur]!.split('/').filter(Boolean))
      } else if (!exist.includes(cur)) missing = true
    }
    const real = `/${out.join('/')}`
    if (real !== '/' && !exist.includes(real)) throw new Error('ENOENT')
    return { realPath: real }
  }
}

const H = '/h' // repo mode harness dir
const EXIST = ['/h', '/h/tasks', '/h/tasks/T1', '/h/tasks/T1/evidence', '/h/tasks/T1/evidence/old.png', '/h/MEMORY.md', '/outside', '/proj', '/proj/.git',
  '/proj/.git/hooks', '/proj/AGENTS.md', '/proj/.claude', '/proj/.claude/settings.json', '/home', '/home/u', '/home/u/.bashrc', '/h2', '/h2/tasks', '/h2/tasks/T1',
  '/h2/tasks/T1/evidence', '/home/u/.harness', '/home/u/.harness/projects', '/home/u/.harness/projects/p', '/home/u/.harness/projects/p/tasks',
  '/home/u/.harness/projects/p/tasks/T1', '/home/u/.harness/projects/p/tasks/T1/evidence', '/h/tasks/T1/evidence/lnk', '/h/tasks/T1/evidence/flnk']
const LINKS = { '/h/tasks/T1/evidence/lnk': '/outside', '/h/tasks/T1/evidence/flnk': '/h/MEMORY.md', '/hlink': '/h' }
const stat = fakeStat([...EXIST, '/hlink'], LINKS)
const denied = (root: string, p: unknown, cwd = '/proj', user = '/home/u', s = stat) => testerWriteDenied(root, p, cwd, user, s)

test('isTesterType: the kit name and the bare name only', () => {
  expect([isTesterType('dh:tester'), isTesterType('tester'), isTesterType('dh:qa-verifier'), isTesterType('dh:tester2'), isTesterType(undefined)]).toEqual([true, true, false, false, false])
  expect([isTesterType('Tester'), isTesterType('DH:Tester'), isTesterType('DH:TESTER2')]).toEqual([true, true, false]) // case does not matter
})

// aceite 1
test('S1 write outside tasks/<id>/evidence/ is denied, with the rule in the message', async () => {
  for (const p of ['/proj/.git/hooks/pre-commit', '~/.bashrc', 'AGENTS.md', '.claude/settings.json', '../outside/x', '/h/tasks/T1/evidence/../../MEMORY.md',
    '/h/tasks/T1/evidence/lnk/x', '/h/tasks/T1/evidence/flnk', '/h/tasks/T1/evidence', '/h/tasks/evidence/x.md', '/h/tasks/T1/evidenceX/a', '/h/tasks/T1/T2/evidence/a',
    '/h/tasks/T1/evidence/new/../a.md', '/h/tasks/T1/evidence/new/./a.md', '/h/tasks/T1/evidence/new/../../../MEMORY.md','/h/tasks/T1/evidence/new/../../x', '/h/MEMORY.md', '/h/tasks/T1/TASK.md', '/etc/passwd', '', undefined, 5, '//srv/share/x', 'C:\\x']) {
    expect(await denied(H, p)).toContain('tasks/<id>/evidence/')
  }
})

test('S1 a text-prefix sibling of the harness dir is not inside it (segments, not prefixes)', async () => {
  expect(await denied(H, '/h2/tasks/T1/evidence/a.md')).toContain('evidence')
  expect(await denied('/h2', '/h/tasks/T1/evidence/a.md')).toContain('evidence')
})

// aceite 2
test('S1 write inside tasks/<id>/evidence/ passes: absolute, relative, ~, new file, new folder, old file', async () => {
  expect(await denied(H, '/h/tasks/T1/evidence/tester-report.md')).toBe(undefined)
  expect(await denied(H, '/h/tasks/T1/evidence/old.png')).toBe(undefined)
  expect(await denied(H, '/h/tasks/T1/evidence/sub/deeper/a.png')).toBe(undefined)
  expect(await denied(H, '/h/tasks/NEW/evidence/a.md')).toBe(undefined)
  expect(await denied(H, 'tasks/T1/evidence/a.md', '/h')).toBe(undefined)
  expect(await denied(H, 'evidence/a.md', '/h/tasks/T1')).toBe(undefined)
  expect(await denied(H, '/h/tasks/T1/evidence/./a.md')).toBe(undefined)
  const g = '/home/u/.harness/projects/p' // global mode
  expect(await denied(g, '/home/u/.harness/projects/p/tasks/T1/evidence/a.md')).toBe(undefined)
  expect(await denied(g, '~/.harness/projects/p/tasks/T1/evidence/a.md')).toBe(undefined)
  expect(await denied(g, '~/.harness/projects/p/MEMORY.md')).toContain('evidence')
})

// POSIX: `\` is an ordinary character, so `evidence\x` is one folder name beside `evidence`, not a child of it.
test('S1 a backslash is not a separator on POSIX', async () => {
  for (const p of ['/h/tasks/T1/evidence\\a.md', '/h/tasks/T1\\evidence/a.md', '/h/tasks/T1/evidence\\sub\\a.md', 'evidence\\a.md']) {
    expect([p, await denied(H, p, '/h/tasks/T1')]).toEqual([p, expect.stringContaining('tasks/<id>/evidence/')])
  }
  expect(await denied(H, '/h/tasks/T1/evidence/a\\b.md')).toBe(undefined) // a name with a backslash inside evidence/ is just a name
})

test('S1 a harness dir reached through a link is compared by its real path', async () => {
  expect(await denied('/hlink', '/h/tasks/T1/evidence/a.md')).toBe(undefined)
  expect(await denied(H, '/hlink/tasks/T1/evidence/a.md')).toBe(undefined)
  expect(await denied('/hlink', '/hlink/MEMORY.md')).toContain('evidence')
})

test('S1 a file system that withholds the real path, or fails, denies', async () => {
  expect(await denied(H, '/h/tasks/T1/evidence/a.md', '/proj', '/home/u', async () => ({}))).toContain('evidence')
  expect(await denied(H, '/h/tasks/T1/evidence/a.md', '/proj', '/home/u', async () => { throw new Error('EACCES') })).toContain('evidence')
})

// aceites 4 to 6
test('S2 loopback http(s) is not ours', () => {
  for (const u of ['http://localhost:3000', 'http://127.0.0.1:8080/x', 'http://[::1]:5173', 'https://localhost/', 'http://127.1/', 'http://127.255.0.3/a?b=c', 'http://LOCALHOST', 'http://2130706433/']) {
    expect(urlVerdict(u)).toBe(undefined)
  }
})

test('S2 the question shows the whole url (query included), cut at 200 characters, and names the host', () => {
  const q = urlVerdict('https://example.com/p?d=secret-value')
  expect(q?.reason).toContain('https://example.com/p?d=secret-value')
  expect(q?.reason).toContain('`example.com`')
  const long = urlVerdict(`https://example.com/?d=${'x'.repeat(500)}`)!.reason
  expect(long).toContain(`https://example.com/?d=${'x'.repeat(200 - 'https://example.com/?d='.length)}… (+${`https://example.com/?d=${'x'.repeat(500)}`.length - 200} caracteres)`)
  expect(long).not.toContain('x'.repeat(200))
  const r300 = urlVerdict(`https://example.com/${'a'.repeat(280)}`)!.reason
  expect(r300).toContain(`(+${'https://example.com/'.length + 280 - 200} caracteres)`)
  expect(urlVerdict('https://example.com/p')!.reason).not.toContain('caracteres)')
})

test('S2 the question shows the normalized href and no raw newline, space or control character', () => {
  const r = urlVerdict('https://example.com/a b\nc\td')!.reason
  expect(r).toContain('https://example.com/a%20bcd') // the parser's own spelling (it drops tab and newline)
  expect(r).not.toMatch(/[\n\t\r]| b /)
  expect(ASK_NAV('h\u001b[31m', 'https://e.com/\u0007x')).toContain('\\u001b')
  expect(ASK_NAV('h\u001b[31m', 'https://e.com/\u0007x')).not.toMatch(/[\u0000-\u001f]/)
})

test('S2 a raw backtick in the host or the query cannot close the code span of the question', () => {
  const r = urlVerdict('https://example.com/?q=a`b')!.reason
  expect(r).toContain('?q=a\\u0060b')
  expect(r.match(/`/g)!.length).toBe(4) // only the two code spans of the message
  expect(ASK_NAV('h`x', 'https://e.com/')).toContain('h\\u0060x')
})

test('S1 a value that is not text never goes through String(): a constant message, no throw', async () => {
  const stat: Stat = async () => undefined
  const bad = { toString: null }
  for (const input of [{ filename: bad }, { path: bad }]) expect(await outputPathDenied('mcp__playwright__browser_take_screenshot', input, '/h', stat)).toContain('valor que não é texto')
  expect(await testerWriteDenied('/h', bad, '/', '', stat)).toContain('valor que não é texto')
  expect(WRITE_MSG('a`b')).toContain('a\\u0060b')
  expect(navVerdict('mcp__playwright__browser_navigate', { url: bad })?.decision).toBe('deny')
})

test('S2 an external host asks, naming the host', () => {
  for (const [u, host] of [['https://example.com/?d=x', 'example.com'], ['http://localhost.evil.com', 'localhost.evil.com'], ['http://127.0.0.1.evil.com', '127.0.0.1.evil.com'],
    ['http://localhost@evil.com', 'evil.com'], ['http://0.0.0.0:3000', '0.0.0.0'], ['http://[::ffff:127.0.0.1]/', '[::ffff:7f00:1]'], ['http://localhost.:3000', 'localhost.'],
    ['http://evil.localhost/', 'evil.localhost'], ['http://notlocalhost/', 'notlocalhost'],
    ['http://128.0.0.1/', '128.0.0.1'], ['http://user:' + 'pw' + '@example.org:99/', 'example.org'], ['HTTPS://EXAMPLE.com', 'example.com'], ['http://127.0.0.1@evil.com/', 'evil.com']] as const) {
    const v = urlVerdict(u)
    expect([u, v?.decision, v?.reason]).toEqual([u, 'ask', expect.stringContaining(`\`${host}\``)])
  }
})

test('S2 a scheme that is not http(s), or a url that does not parse, is denied', () => {
  for (const u of ['file:///etc/passwd', 'data:text/html,<b>x', 'javascript:alert(1)', 'ftp://h/x', 'blob:http://localhost/x', 'chrome://settings', 'about:blank', 'FILE:///x',
    'localhost:3000', 'example.com', '', ' ', '//evil.com', 'http://', 'http://[::1', 5, null, {}, ['http://localhost']]) {
    expect([u, urlVerdict(u)?.decision]).toEqual([u, 'deny'])
  }
})

// aceite 7
test('S2 navVerdict: every playwright tool with a url, and nothing else', () => {
  expect(navVerdict('mcp__playwright__browser_navigate', { url: 'https://example.com' })?.decision).toBe('ask')
  expect(navVerdict('mcp__playwright__browser_tabs', { action: 'new', url: 'file:///etc/passwd' })?.decision).toBe('deny')
  expect(navVerdict('mcp__playwright__browser_click', { url: 'https://example.com' })?.decision).toBe('ask')
  expect(navVerdict('mcp__playwright__browser_navigate', { url: 'http://localhost:3000' })).toBe(undefined)
  expect(navVerdict('mcp__playwright__browser_tabs', { action: 'new' })).toBe(undefined)
  expect(navVerdict('mcp__playwright__browser_tabs', { action: 'list' })).toBe(undefined)
  expect(navVerdict('mcp__playwright__browser_snapshot', {})).toBe(undefined)
  expect(navVerdict('mcp__playwright__browser_snapshot', undefined)).toBe(undefined)
  expect(navVerdict('mcp__playwright__browser_navigate', { url: null })?.decision).toBe('deny') // a url that is there but not text
  expect(navVerdict('Read', { url: 'https://example.com' })).toBe(undefined)
  expect(navVerdict('mcp__other__navigate', { url: 'https://example.com' })).toBe(undefined)
})

// SEC-042 S1 for the MCP server: `filename`/`path` of any playwright tool follows the Write rule, absolute only.
test('S1 mcp filename: outside evidence/, relative, `..` and a link out are denied; inside passes; other tools and keys are not ours', async () => {
  const od = (tool: unknown, input: unknown, root = H) => outputPathDenied(tool, input, root, stat)
  const shot = 'mcp__playwright__browser_take_screenshot'
  for (const f of ['/home/u/.bashrc', '~/.bashrc', '~', '~/.harness/projects/p/tasks/T1/evidence/a.png', '/proj/AGENTS.md', '/h/tasks/T1/evidence\\a.png', 'a.png', 'tasks/T1/evidence/a.png', '/h/tasks/T1/evidence/../../MEMORY.md', '/h/tasks/T1/evidence/lnk/x.png', '/h/tasks/page-1.png', '', 5, null]) {
    expect([f, await od(shot, { filename: f })]).toEqual([f, expect.stringContaining('tasks/<id>/evidence/')])
  }
  expect(await od('mcp__playwright__browser_snapshot', { filename: '/etc/passwd' })).toContain('evidence')
  expect(await od('mcp__playwright__browser_console_messages', { path: '/etc/passwd' })).toContain('evidence')
  expect(await od(shot, { filename: '/h/tasks/T1/evidence/a.png', path: 'rel' })).toContain('evidence')
  expect(await od(shot, { filename: '/h/tasks/T1/evidence/a.png' })).toBe(undefined)
  expect(await od(shot, { filename: '/h/tasks/NEW/evidence/sub/a.png' })).toBe(undefined)
  expect(await od(shot, { filename: '/home/u/.harness/projects/p/tasks/T1/evidence/a.png' }, '/home/u/.harness/projects/p')).toBe(undefined) // literal absolute; `~` is never expanded
  // a relative name is denied even when `/` + it would land inside evidence/ (root `/`): the absolute-only check is what denies it
  expect(await od(shot, { filename: 'tasks/T1/evidence/a.png' }, '/')).toContain('evidence')
  expect(await od(shot, { filename: '/tasks/T1/evidence/a.png' }, '/')).toBe(undefined)
  expect(await od(shot, {})).toBe(undefined)
  expect(await od(shot, undefined)).toBe(undefined)
  expect(await od('Write', { filename: '/etc/passwd' })).toBe(undefined)
  expect(await od('mcp__other__x', { filename: '/etc/passwd' })).toBe(undefined)
})

test('S2 the checks are linear: a very long host and a very long path answer fast', async () => {
  const t = Date.now()
  urlVerdict(`https://${'a.'.repeat(50_000)}com/`)
  urlVerdict(`http://localhost/${'/'.repeat(200_000)}`)
  await denied(H, `/h/tasks/T1/evidence/${'a/'.repeat(500)}x`)
  await denied(H, '/'.repeat(100_000))
  expect(Date.now() - t).toBeLessThan(5_000)
})
