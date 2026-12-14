import { expect, mock, test } from 'claude-code/testing'
import { warnWrite } from './lib/warn'
import { isHarnessPath } from './lib/gate'
import { composeTriageSection, detectVetoes, lastTriageRow, levelInForce, freshTriage, lockFromDiff, parseForce, readTriageSetting, validateBlindBrief, briefBase, kindOf } from './lib/triage'
import { parseHarness } from './lib/gate'

// Card 440 (ADR-020): the triage lock of the mod. Pure helpers first, then the engine world (prompt.submit, prompt.compose,
// agent.spawn) with a fake git. Module state is shared across tests: each test starts with its own prompt.submit.
const T0 = Date.parse('2026-12-11T19:00:00Z')
const CWD = '/tp'
const HOME = '/h/metrics/tp/TRIAGE.md'
const HEADER = '| data | id da tarefa | nível proposto | nível final | motivo ou veto | sinais | forçado pelo dono | subida pós-diff | resultado do verificador | modelo da sessão | hash do brief | reaberto |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n'
// The example row of the skill `triage` (.skills/triage/SKILL.md, section "Registro TRIAGE.md"), verbatim.
const SKILL_ROW = '| 2026-12-11T19:04:00Z | T-12 | simples | — | sem veto; 2 arquivos de produção, 15 linhas | 2 arquivos, 15 linhas, 1 chamador | não | — | — | sonnet | — | — |'
const row = (stamp: string, proposed: string, final = '—') => `| ${stamp} | T-1 | ${proposed} | ${final} | m | s | não | — | — | sonnet | — | — |`
const BRIEF = '## Pedido original\nrenomear x\n\n## Critério de aceite\nx vira y\n\n## Base\nabc1234\n\n## Diff\ngit diff abc1234'

// ---- pure helpers ----

test('T1 each veto word is read by its own list, accent-insensitive', () => {
  const cases: [string, string][] = [
    ['V1', 'ajuste a autenticação'], ['V1', 'o token expira'], ['V2', 'nova migração'], ['V2', 'mexe no banco de dados'],
    ['V3', 'duas goroutines'], ['V3', 'corrida: ao mesmo tempo'], ['V4', 'muda o contrato da API'], ['V4', 'edita .skills/x'],
    ['V8', 'faz o deploy'], ['V8', 'sobe a infra'],
  ]
  for (const [v, t] of cases) expect(detectVetoes(t)).toContain(v as any)
  expect(detectVetoes('renomeie a variável foo para bar')).toEqual([])
})

test('T2 force words: completo wins over simples (V9); neither word is no force', () => {
  expect(parseForce('faça no fluxo completo')).toBe('completo')
  expect(parseForce('é simples, só renomeie')).toBe('simples')
  expect(parseForce('simples? não, completo')).toBe('completo')
  expect(parseForce('renomeie foo')).toBe(undefined)
  expect(detectVetoes('fluxo completo')).toContain('V9')
})

test('T3 triage: off is read only when explicit', () => {
  expect(readTriageSetting('name: x\ntriage: off\n')).toBe('off')
  expect(readTriageSetting('triage: "off"  # no\n')).toBe('off')
  expect(readTriageSetting('name: x\n')).toBe('on')
  expect(readTriageSetting('triage: on\n')).toBe('on')
  expect(readTriageSetting('# triage: off\n')).toBe('on')
})

test('T4 the section text: forbids simples on a veto, warns on a forced simples, says nothing when clean', () => {
  expect(composeTriageSection(['V1', 'V4'])).toContain('SIMPLES PROIBIDO: V1, V4')
  expect(composeTriageSection(['V1'], 'simples')).toContain('forçou SIMPLES contra V1')
  expect(composeTriageSection([], 'simples')).toBe(undefined)
  expect(composeTriageSection(['V9'], 'completo')).toContain('COMPLETO')
  expect(composeTriageSection([])).toBe(undefined)
})

test('T5 the TRIAGE.md row: the skill example parses; level = final when not a dash, else proposed', () => {
  expect(lastTriageRow(HEADER + SKILL_ROW + '\n')).toEqual({ at: Date.parse('2026-12-11T19:04:00Z'), level: 'simples' })
  expect(lastTriageRow(HEADER + row('2026-12-11T19:04:00Z', 'simples', 'completo'))?.level).toBe('completo')
  expect(lastTriageRow(HEADER + row('2026-12-11T19:04:00Z', 'investigação'))?.level).toBe('investigacao')
})

test('T6 the last row is the truth; header-only, bad stamp, 11 cells, unknown level and prose are undecidable', () => {
  expect(lastTriageRow(HEADER + row('2026-12-11T19:01:00Z', 'completo') + '\n' + row('2026-12-11T19:02:00Z', 'simples'))?.level).toBe('simples')
  expect(lastTriageRow(HEADER)).toBe(undefined)
  expect(lastTriageRow('')).toBe(undefined)
  expect(lastTriageRow(HEADER + row('2026-12-11 19:01', 'simples'))).toBe(undefined)
  expect(lastTriageRow(HEADER + row('2026-13-45T19:01:00Z', 'simples'))).toBe(undefined)
  expect(lastTriageRow(HEADER + row('2026-12-11T19:01:00Z', 'enxuto'))).toBe(undefined)
  expect(lastTriageRow(HEADER + '| 2026-12-11T19:01:00Z | T-1 | simples |')).toBe(undefined)
  expect(lastTriageRow(HEADER + row('2026-12-11T19:01:00Z', 'completo') + '\nnota solta')).toEqual({ at: Date.parse('2026-12-11T19:01:00Z'), level: 'completo' })
})

test('T7 levelInForce order: off, force completo, rise, planner/architect/reviewer, force simples, veto, row, presumed', () => {
  const s = () => freshTriage()
  const at = Date.parse('2026-12-11T19:04:00Z')
  expect(levelInForce({ ...s(), setting: 'off' }).level).toBe('completo')
  expect(levelInForce({ ...s(), force: 'completo' }).level).toBe('completo')
  expect(levelInForce({ ...s(), vetoes: ['V1'] }).level).toBe('completo')
  expect(levelInForce({ ...s(), force: 'simples', vetoes: ['V1'] })).toEqual({ level: 'simples', presumed: false, accepted: ['V1'] })
  expect(levelInForce({ ...s(), submittedAt: T0 }, { at, level: 'completo' }).level).toBe('completo')
  expect(levelInForce({ ...s(), submittedAt: T0 }, { at, level: 'simples' })).toEqual({ level: 'simples', presumed: false, accepted: [] })
  expect(levelInForce({ ...s(), submittedAt: T0 }, { at, level: 'perguntar' })).toEqual({ level: 'simples', presumed: true, accepted: [] })
  expect(levelInForce(s())).toEqual({ level: 'simples', presumed: true, accepted: [] })
})

test('T8 a row older than the last prompt does not count (the stamp is compared by second)', () => {
  const s = { ...freshTriage(), submittedAt: T0 + 500 }
  expect(levelInForce(s, { at: T0 - 1000, level: 'completo' }).presumed).toBe(true)
  expect(levelInForce(s, { at: T0, level: 'completo' })).toEqual({ level: 'completo', presumed: false, accepted: [] })
})

test('T9 P8: rise and dispatched planner/architect/reviewer beat a forced simples; the level never descends', () => {
  const forced = { ...freshTriage(), force: 'simples' as const, vetoes: ['V1' as const] }
  expect(levelInForce({ ...forced, lockRose: true }).level).toBe('completo')
  for (const a of ['implementation-planner', 'architect', 'reviewer']) expect(levelInForce({ ...forced, dispatched: new Set([a]) }).level).toBe('completo')
  expect(levelInForce({ ...forced, dispatched: new Set(['builder', 'qa-verifier']) }).level).toBe('simples')
})

test('T10 the blind brief: four headings in order, each with a body, no builder account', () => {
  expect(validateBlindBrief(BRIEF)).toBe(undefined)
  expect(validateBlindBrief('x')).toContain('## Pedido original')
  expect(validateBlindBrief(BRIEF.replace('## Base\nabc1234\n\n', ''))).toContain('## Base')
  expect(validateBlindBrief(BRIEF.replace('x vira y', ''))).toContain('vazia')
  expect(validateBlindBrief('## Critério de aceite\ny\n## Pedido original\nx\n## Base\nb\n## Diff\nd')).toContain('fora de ordem')
  expect(validateBlindBrief(BRIEF + '\n\nO builder disse que passou')).toContain('relato')
  expect(validateBlindBrief(BRIEF + '\n\n## Plano\nfaça assim')).toContain('relato')
  expect(briefBase(BRIEF)).toBe('abc1234')
  expect(briefBase(BRIEF.replace('abc1234', '--output=/x'))).toBe(undefined)
})

test('T10b a Base that is not a plain ref is an invalid brief, and the reason states the expected format', () => {
  for (const bad of ['commit abc1234', '--output=/x', 'a b']) {
    const why = validateBlindBrief(BRIEF.replace('abc1234\n\n## Diff', `${bad}\n\n## Diff`).replace('git diff abc1234', 'git diff x'))
    expect(why).toContain('referência simples do git')
    expect(why).toContain(bad)
  }
  for (const good of ['main', 'HEAD~1', 'origin/main', 'v1.2.0']) expect(validateBlindBrief(BRIEF.replace('abc1234\n\n## Diff', `${good}\n\n## Diff`))).toBe(undefined)
})

const sig = (files: [string, number][], added: [string, string][] = []) => ({ files: files.map(([path, lines]) => ({ path, lines, kind: kindOf(path) })), added: added.map(([path, line]) => ({ path, line })) })

test('T11 post-diff lock: one entry per row of the size table', () => {
  expect(lockFromDiff(sig([['a.go', 20], ['b.go', 20]])).rises).toBe(false)
  expect(lockFromDiff(sig([['a.go', 20], ['b.go', 21]])).rises).toBe(true) // 41 lines
  expect(lockFromDiff(sig([['a.go', 1], ['b.go', 1], ['c.go', 1], ['d.go', 1]])).rises).toBe(true) // 4 files
  expect(lockFromDiff(sig([['a.md', 20], ['b.md', 20]])).rises).toBe(false)
  expect(lockFromDiff(sig([['a.md', 1], ['b.md', 1], ['c.md', 1]])).rises).toBe(true) // 3 text files
  expect(lockFromDiff(sig([['a.md', 41]])).rises).toBe(true)
  expect(lockFromDiff(sig([['a_test.go', 500], ['b_test.go', 500], ['c_test.go', 5], ['d_test.go', 5]])).rises).toBe(false) // tests are not counted
  expect(lockFromDiff(sig([['a.go', 38], ['x.md', 38]])).rises).toBe(false) // mixed: each side has its own limit
})

test('T12 a comment-only change in a code file is production, not text', () => {
  expect(kindOf('src/a.ts')).toBe('production')
  expect(lockFromDiff(sig([['a.ts', 41]], [['a.ts', '// only a comment']])).rises).toBe(true)
})

test('T13 path vetoes V2, V4, V8: inside the glob rises, outside does not', () => {
  for (const p of ['db/migrations/001.sql', 'schema.prisma', 'x.sql', '.agents/a.md', 'adapters/claude-code/plugin/hooks/panel.ts', 'docs/contrato.md', 'docs/adr/ADR-1.md', 'Dockerfile', '.github/workflows/ci.yml', 'infra/main.tf']) {
    expect(lockFromDiff(sig([[p, 1]])).rises).toBe(true)
  }
  for (const p of ['src/main.go', 'docs/guia.md', 'README.md', 'internal/migrator.go']) expect(lockFromDiff(sig([[p, 1]])).rises).toBe(false)
})

test('T13b V1 reads the singular and the plural of credencial, credential, token; V3 reads mutex and mutexes', () => {
  for (const w of ['credencial', 'credenciais', 'credential', 'credentials', 'token', 'tokens']) expect(lockFromDiff(sig([['a.go', 1]], [['a.go', `x := ${w}`]])).reasons.join()).toContain('V1')
  for (const w of ['mutex', 'mutexes', 'goroutine', 'goroutines']) expect(lockFromDiff(sig([['a.go', 1]], [['a.go', `var ${w}`]])).reasons.join()).toContain('V3')
  expect(detectVetoes('guarde a credencial')).toContain('V1')
  expect(detectVetoes('dois mutexes')).toContain('V3')
})

test('T14 word vetoes read ADDED lines only, in new files too; V5, V6, V7 and V9 never rise', () => {
  expect(lockFromDiff(sig([['a.go', 1]], [['a.go', 'tok := token']])).rises).toBe(true)
  expect(lockFromDiff(sig([['a.go', 1]], [['a.go', 'go func() { spawnWorker() }']])).rises).toBe(true)
  expect(lockFromDiff(sig([['a.go', 1]], [['a.go', 'x := 1']])).rises).toBe(false) // a removed or context line is not in `added`
  expect(lockFromDiff(sig([['a.go', 1]], [['a.go', 'refactor']])).rises).toBe(false) // V5/V6/V7 words
})

test('T15 criterion 12: an accepted veto does not rise by itself; size and the other vetoes still do', () => {
  expect(lockFromDiff(sig([['db/migrations/1.sql', 1]]), ['V2']).rises).toBe(false)
  expect(lockFromDiff(sig([['db/migrations/1.sql', 41]]), ['V2']).rises).toBe(true)
  expect(lockFromDiff(sig([['db/migrations/1.sql', 1]]), ['V1']).rises).toBe(true)
})

test('T16 gate.ts reads `metrics`; without it the field is absent', () => {
  expect(parseHarness('{"mode":"repo","dir":"/p/.harness","metrics":"/h/metrics/p"}')).toEqual({ mode: 'repo', dir: '/p/.harness', metrics: '/h/metrics/p' })
  expect(parseHarness('{"mode":"repo","dir":"/p/.harness"}')).toEqual({ mode: 'repo', dir: '/p/.harness' })
  expect(parseHarness('{"mode":"repo","dir":"/p/.harness","metrics":"rel/x"}')).toEqual({ mode: 'repo', dir: '/p/.harness' })
  expect(parseHarness('{"mode":"none","metrics":"/h/metrics/p"}')).toEqual({ mode: 'none', dir: '', metrics: '/h/metrics/p' })
})

// ---- the engine world ----

type W = { cwd?: string; triage?: string; yaml?: string; metrics?: boolean; numstat?: string; patch?: string; others?: string; gitFails?: boolean; files?: Record<string, string> }
const ok = (stdout: string) => ({ value: { exitCode: 0, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }) as any
const fail = () => ({ value: { exitCode: 128, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }) as any

function world(on: any, w: W = {}) {
  const cwd = w.cwd ?? CWD
  mock.clock(on, { now: T0 })
  const git: string[][] = []
  const spawned: any[] = []
  on('session.cwd', () => ({ value: cwd }) as any)
  on('prompt.compose', () => ({ sections: [] }) as any)
  on('session.usage', () => ({ value: { startedAt: 0, context: { window: 100, percent: 1, tokens: 1 }, rateLimits: [] } }) as any)
  on('fs.read', (_$: any, e: any) => {
    if (e.path === HOME && w.triage !== undefined) return { value: w.triage } as any
    if (e.path.endsWith('/project.yaml') && w.yaml !== undefined) return { value: w.yaml } as any
    if (w.files?.[e.path] !== undefined) return { value: w.files[e.path] } as any
    throw new Error('ENOENT')
  })
  on('fs.exists', () => ({ value: false }) as any)
  on('process.run', (_$: any, e: any) => {
    if (e.argv[1] === 'harness-path') return ok(JSON.stringify({ mode: 'repo', dir: `${cwd}/.harness`, ...(w.metrics === false ? {} : { metrics: '/h/metrics/tp' }) }))
    if (e.argv[3] === 'rev-parse') return fail()
    git.push(e.argv)
    if (w.gitFails) return fail()
    if (e.argv[3] === 'ls-files') return ok(w.others ?? '')
    return ok(e.argv.includes('--numstat') ? (w.numstat ?? '') : (w.patch ?? ''))
  })
  on('session.start', () => ({ cwd }) as any)
  on('tool.call', () => ({ result: 'ok' }) as any)
  on('prompt.submit', (_$: any, e: any) => ({ text: e.text }) as any)
  on('agent.spawn', (_$: any, e: any) => { spawned.push(e); return { agentId: `ag${spawned.length}`, model: 'm' } as any })
  return { git, spawned }
}

const INPUT = { model: 'm', promptModel: 'm', surfaces: [], tools: [], outputStyle: null, traits: [] }
const submit = ($: any, text: string, kind = 'composer') => $.prompt.submit({ text, origin: { kind } } as any)
const triageText = async ($: any) => (((await $.prompt.compose(INPUT)) as any).sections as { id: string; text: string }[]).find(s => s.id === 'dh:triage')?.text
const spawn = ($: any, subagentType: string, prompt = BRIEF) => $.agent.spawn({ prompt, description: 'd', subagentType } as any) as Promise<any>
const denied = (r: any) => String(r.deny ?? '')
const fresh = `${HEADER}${row('2026-12-11T19:04:00Z', 'simples')}\n`
const stale = `${HEADER}${row('2026-12-11T18:00:00Z', 'completo')}\n`

test('E1 a prompt with a veto word adds the triage section; a clean prompt adds none', async ($, on) => {
  world(on)
  await submit($, 'ajuste a autenticação do login')
  expect(await triageText($)).toContain('SIMPLES PROIBIDO: V1')
  await submit($, 'renomeie foo para bar')
  expect(await triageText($)).toBe(undefined)
})

test('E2 criterion 13: triage: off adds no section and never blocks', async ($, on) => {
  world(on, { yaml: 'triage: off\n' })
  await submit($, 'ajuste a autenticação do login')
  expect(await triageText($)).toBe(undefined)
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('')
})

test('E3 forced simples with a veto passes, with the one-line warning (criterion 11/12)', async ($, on) => {
  world(on, { triage: fresh })
  await submit($, 'é simples, só mude o token de teste')
  expect(await triageText($)).toContain('forçou SIMPLES contra V1')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toBe('')
})

test('E4 the owner asked for completo: the section says so and a qa-verifier without a brief is not blocked', async ($, on) => {
  world(on)
  await submit($, 'faça no fluxo completo')
  expect(await triageText($)).toContain('COMPLETO')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('')
})

test('E5 a veto word without force: completo, no brief needed', async ($, on) => {
  world(on)
  await submit($, 'ajuste a autenticação')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('')
})

test('E6 levels undecidable: presumed simples, a bad brief is denied with both exits; a good brief passes', async ($, on) => {
  world(on)
  await submit($, 'renomeie foo para bar')
  const r = denied(await spawn($, 'dh:qa-verifier', 'x'))
  expect(r).toContain('presume SIMPLES')
  expect(r).toContain('## Pedido original')
  expect(r).toContain('TRIAGE.md')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toBe('')
})

test('E7 no `metrics` in dh harness-path: source 7 undecidable, presumed simples, even with a TRIAGE.md at the old place', async ($, on) => {
  world(on, { cwd: '/tp-nometrics', metrics: false, triage: stale })
  await submit($, 'renomeie foo para bar')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toContain('presume SIMPLES')
})

test('E8 source 7: a fresh completo row lifts the brief; a fresh simples row asks for it; an old row is ignored', async ($, on) => {
  const w = { triage: `${HEADER}${row('2026-12-11T19:04:00Z', 'completo')}\n` }
  world(on, w)
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('')
  w.triage = fresh
  await submit($, 'renomeie foo')
  const r = denied(await spawn($, 'dh:qa-verifier', 'x'))
  expect(r).toContain('verificador cego')
  expect(r).not.toContain('presume')
  w.triage = stale
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toContain('presume SIMPLES')
})

test('E9 the skill example row, as the coordinator would write it, is read by the mod (final level)', async ($, on) => {
  world(on, { triage: `${HEADER}${SKILL_ROW}\n` })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toContain('verificador cego')
})

// The reviewer goes before the builder: after one, the reviewer code needs the pointer (card 440 phase 2, blindpack R3/R7).
test('E10 without a builder before it, no agent is denied', async ($, on) => {
  const w = world(on)
  await submit($, 'renomeie foo')
  for (const t of ['dh:reviewer', 'dh:builder', 'dh:implementation-planner', 'Explore', 'general-purpose']) expect(denied(await spawn($, t, 'x'))).toBe('')
  expect(w.spawned.length).toBe(5)
})

test('E11 a diff past the ceiling denies the spawn once, sets the rise, and the redispatch (completo) passes', async ($, on) => {
  const w = world(on, { triage: fresh, numstat: '30\t20\ta.go\n' })
  await submit($, 'renomeie foo')
  const r = denied(await spawn($, 'dh:qa-verifier'))
  expect(r).toContain('Subi de SIMPLES para COMPLETO')
  expect(r).toContain('produção: 1 arquivos, 50 linhas')
  expect(w.git.some(a => a.includes('abc1234'))).toBe(true)
  expect(denied(await spawn($, 'dh:qa-verifier'))).toBe('') // lockRose: completo, never descends
})

test('E12 a small clean diff passes', async ($, on) => {
  world(on, { triage: fresh, numstat: '5\t1\ta.go\n', patch: '+++ b/a.go\n+x := 1\n' })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toBe('')
})

test('E12b a veto word in an added line rises', async ($, on) => {
  world(on, { triage: fresh, numstat: '5\t1\ta.go\n', patch: '+++ b/a.go\n+cmd := exec.Command(x)\n' })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toContain('V3')
})

test('E13 untracked files are read as added lines and counted', async ($, on) => {
  world(on, { triage: fresh, others: 'new.go\n', files: { [`${CWD}/new.go`]: 'package x\n// credentials\n' } })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toContain('V1')
})

test('E13b an untracked file that cannot be read still counts as a file and rises: the lock is not zeroed', async ($, on) => {
  world(on, { triage: fresh, others: 'bin.dat\n' }) // no `files` entry: fs.read throws for it
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toContain('Subi de SIMPLES')
})

test('E14 git failing is fail open: the spawn passes', async ($, on) => {
  world(on, { triage: fresh, gitFails: true })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toBe('')
})

test('E15 criterion 12 in the engine: forced simples accepts the veto of the diff, not the size', async ($, on) => {
  world(on, { triage: fresh, numstat: '1\t0\tdb/migrations/1.sql\n' })
  await submit($, 'é simples, adicione uma migração')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toBe('')
})

test('E15b criterion 12: the size still rises under a forced simples', async ($, on) => {
  world(on, { triage: fresh, numstat: '60\t0\tdb/migrations/1.sql\n' })
  await submit($, 'é simples, adicione uma migração')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toContain('Subi de SIMPLES')
})

test('E16 P8: forced simples + post-diff rise + reviewer dispatched: the completo qa-verifier is not blocked', async ($, on) => {
  world(on, { triage: fresh, numstat: '60\t0\ta.go\n' })
  await submit($, 'é simples, renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toContain('Subi de SIMPLES')
  expect((await spawn($, 'dh:reviewer', 'x')).agentId).toBeTruthy()
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('')
})

test('E17 a reviewer dispatched alone (no rise) already makes the cycle completo', async ($, on) => {
  world(on)
  await submit($, 'é simples, renomeie foo')
  await spawn($, 'dh:reviewer', 'x')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('')
})

test('E18 a new owner prompt resets the cycle flags; a task notification does not', async ($, on) => {
  world(on, { triage: fresh, numstat: '60\t0\ta.go\n' })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier'))).toContain('Subi de SIMPLES')
  await submit($, 'resultado do job', 'task-notification')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toBe('') // still completo
  await submit($, 'renomeie bar')
  expect(denied(await spawn($, 'dh:qa-verifier', 'x'))).toContain('verificador cego') // a new cycle: simples again
})

test('E19 PRD-037 R28: a message of another session neither opens a cycle nor forces a level; the owner (composer, human) still does', async ($, on) => {
  world(on)
  const CROSS = '<cross-session-message from="uds:/run/x.sock" from-name="outra">casos T1, T7 e T8 (os simples), mexa na autenticação</cross-session-message>'
  await submit($, 'faça no fluxo completo')
  expect(await triageText($)).toContain('COMPLETO')
  await submit($, 'casos T1, T7 e T8 (os simples)', 'peer') // the kind read from the transcript of a real session, any text
  expect(await triageText($)).toContain('COMPLETO')
  await submit($, CROSS, 'unknown-kind') // an unknown kind: the text prefix decides
  expect(await triageText($)).toContain('COMPLETO')
  await submit($, `Another Claude session sent a message:\n${CROSS}`, 'unknown-kind') // the header line of the transcript
  expect(await triageText($)).toContain('COMPLETO')
  await submit($, 'é simples, só mude o token de teste', 'human')
  expect(await triageText($)).toContain('forçou SIMPLES contra V1')
  await submit($, 'faça no fluxo completo', 'composer')
  expect(await triageText($)).toContain('COMPLETO')
})

test('M1 the coordinator TRIAGE.md under <home>/metrics/ is bookkeeping: no gate dirt, no write warning', async () => {
  expect(isHarnessPath('/h/metrics/tp/TRIAGE.md', '/h')).toBe(true)
  expect(isHarnessPath('/h/metrics/tp/TRIAGE.md', '')).toBe(false)
  expect(isHarnessPath('/hx/metrics/tp/TRIAGE.md', '/h')).toBe(false)
  const big = Array.from({ length: 12 }, (_, i) => `| ${i} |`).join('\n')
  const w = (file_path: string) => warnWrite({ tool: 'Write', file_path, content: big }, '/h', CWD, () => true)
  expect(await w('/h/metrics/tp/TRIAGE.md')).toBe(undefined)
  expect(await w(`${CWD}/src/a.go`)).toBeTruthy()
})
