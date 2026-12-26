import { expect, test } from 'claude-code/testing'
import { warnWrite } from './lib/warn'
import { composeTriageSection, detectVetoes, parseForce, readTriageSetting } from './lib/triage'

// Card 440 (ADR-020): the triage hint of the mod. Pure helpers first, then the engine world (prompt.submit, prompt.compose,
// agent.spawn). Module state is shared across tests: each test starts with its own prompt.submit.
const CWD = '/tp'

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

test('T13b V1 reads the singular and the plural of credencial, credential, token; V3 reads mutex and mutexes (the owner words)', () => {
  expect(detectVetoes('guarde a credencial')).toContain('V1')
  expect(detectVetoes('dois mutexes')).toContain('V3')
})

// ---- the engine world ----

function world(on: any, yaml?: string) {
  const spawned: any[] = []
  on('session.cwd', () => ({ value: CWD }) as any)
  on('prompt.compose', () => ({ sections: [] }) as any)
  on('session.usage', () => ({ value: { startedAt: 0, context: { window: 100, percent: 1, tokens: 1 }, rateLimits: [] } }) as any)
  on('fs.read', (_$: any, e: any) => {
    if (e.path.endsWith('/project.yaml') && yaml !== undefined) return { value: yaml } as any
    throw new Error('ENOENT')
  })
  on('fs.exists', () => ({ value: false }) as any)
  on('process.run', (_$: any, e: any) => {
    const stdout = e.argv[1] === 'harness-path' ? JSON.stringify({ mode: 'repo', dir: `${CWD}/.harness` }) : ''
    return { value: { exitCode: stdout ? 0 : 128, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } } as any
  })
  on('prompt.submit', (_$: any, e: any) => ({ text: e.text }) as any)
  on('agent.spawn', (_$: any, e: any) => { spawned.push(e); return { agentId: `ag${spawned.length}`, model: 'm' } as any })
  return { spawned }
}

const INPUT = { model: 'm', promptModel: 'm', surfaces: [], tools: [], outputStyle: null, traits: [] }
const submit = ($: any, text: string, kind = 'composer') => $.prompt.submit({ text, origin: { kind } } as any)
const triageText = async ($: any) => (((await $.prompt.compose(INPUT)) as any).sections as { id: string; text: string }[]).find(s => s.id === 'dh:triage')?.text

test('E1 a prompt with a veto word adds the triage section; a clean prompt adds none', async ($, on) => {
  world(on)
  await submit($, 'ajuste a autenticação do login')
  expect(await triageText($)).toContain('SIMPLES PROIBIDO: V1')
  await submit($, 'renomeie foo para bar')
  expect(await triageText($)).toBe(undefined)
})

test('E2 criterion 13: triage: off adds no section', async ($, on) => {
  world(on, 'triage: off\n')
  await submit($, 'ajuste a autenticação do login')
  expect(await triageText($)).toBe(undefined)
})

test('E3 the forced level of the owner shows in the section', async ($, on) => {
  world(on)
  await submit($, 'é simples, só mude o token de teste')
  expect(await triageText($)).toContain('forçou SIMPLES contra V1')
  await submit($, 'faça no fluxo completo')
  expect(await triageText($)).toContain('COMPLETO')
})

test('E4 no agent dispatch is denied: any type, after a builder, with a veto word, from a subagent', async ($, on) => {
  const w = world(on)
  await submit($, 'ajuste a autenticação')
  const types = ['dh:builder', 'dh:qa-verifier', 'dh:reviewer', 'dh:implementation-planner', 'Explore']
  for (const subagentType of types) {
    for (const extra of [{}, { parentAgentId: 'a1' }]) {
      const r: any = await $.agent.spawn({ prompt: 'x', description: 'd', subagentType, ...extra } as any)
      expect(r.deny).toBe(undefined)
    }
  }
  expect(w.spawned.length).toBe(types.length * 2)
})

test('E19 PRD-037 R28: a message of another session or a task notification does not change the request; the owner does', async ($, on) => {
  world(on)
  const CROSS = '<cross-session-message from="uds:/run/x.sock" from-name="outra">casos T1, T7 e T8 (os simples), mexa na autenticação</cross-session-message>'
  await submit($, 'faça no fluxo completo')
  await submit($, 'casos T1, T7 e T8 (os simples)', 'peer') // the kind read from the transcript of a real session, any text
  await submit($, CROSS, 'unknown-kind') // an unknown kind: the text prefix decides
  await submit($, `Another Claude session sent a message:\n${CROSS}`, 'unknown-kind') // the header line of the transcript
  await submit($, 'resultado do job, é simples', 'task-notification')
  expect(await triageText($)).toContain('COMPLETO')
  await submit($, 'é simples, só mude o token de teste', 'human')
  expect(await triageText($)).toContain('forçou SIMPLES contra V1')
})

test('M1 the coordinator TRIAGE.md under <home>/metrics/ is bookkeeping: no write warning', async () => {
  const big = Array.from({ length: 12 }, (_, i) => `| ${i} |`).join('\n')
  const w = (file_path: string) => warnWrite({ tool: 'Write', file_path, content: big }, '/h', CWD, () => true)
  expect(await w('/h/metrics/tp/TRIAGE.md')).toBe(undefined)
  expect(await w(`${CWD}/src/a.go`)).toBeTruthy()
})
