import { expect, mock, test } from 'claude-code/testing'
import { composePromptList, packLine, parsePointer, validateBlindPointer } from './lib/triage'

// Card 440 phase 1 (ADR-021): the blind pack in the mod. The owner's prompts go to `dh pacote-cego guardar-pedido`, the builder
// dispatch snapshots ANTES.sha256, the verifier gets only the 3-line pointer, which the mod checks with `conferir`.
// Each test runs a fresh mod instance, so a test without a builder dispatch is the "snapshot gone after a reload" case.
const T0 = Date.parse('2026-12-11T19:00:00Z')
const CWD = '/tp'
const SESS = '/tmp/dh-pacote-cego/sessao-S1'
const PACK = `${SESS}/pacote-1`
const HEADER = '| data | id da tarefa | nível proposto | nível final | motivo ou veto | sinais | forçado pelo dono | subida pós-diff | resultado do verificador | modelo da sessão | hash do brief | reaberto |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n'
const SIMPLES = `${HEADER}| 2026-12-11T19:04:00Z | T-1 | simples | — | m | s | não | — | — | sonnet | — | — |\n`
const BASE = 'c'.repeat(40)
const MANIFEST = 'f'.repeat(64)
const POINTER = `Conferência cega. Pacote: ${PACK}\nMANIFEST sha256: ${MANIFEST}\nModo: simples`
const BRIEF = '## Pedido original\nrenomear x\n\n## Critério de aceite\nx vira y\n\n## Base\nabc1234\n\n## Diff\ngit diff abc1234'
const CLEAN = 'base: x\narquivos: 1, linhas: 5\ntamanho: produção 1 arquivos, 5 linhas; texto 0 arquivos, 0 linhas; dentro do limite\nvetos: nenhum\ncaminho crítico tocado: não\ngate: não rodado (--sinais)\n'
const BIG = CLEAN.replace('dentro do limite', 'acima do limite (produção 3 arquivos e 40 linhas, texto 2 e 40)').replace('5 linhas;', '50 linhas;')
const SINAIS = ['triagem', 'depois', '--sinais', BASE]
const shaOf = (n: number) => n.toString(16).padStart(64, '0') // the fake dh numbers the saved prompts 1, 2, ...

type W = { triage?: string; files?: Record<string, string>; conferir?: [number, string]; dhThrows?: boolean; signals?: string; dhFails?: boolean; mode?: string; cwdThrows?: boolean; sid?: string }
const res = (exitCode: number, stdout = '', stderr = '') => ({ value: { exitCode, stdout, stderr, isStdoutTruncated: false, isStderrTruncated: false } }) as any

function world(on: any, w: W = {}) {
  mock.clock(on, { now: T0 })
  mock.env(on, { TMPDIR: '/tmp', HOME: '/h' })
  const dh: { args: string[]; stdin?: string }[] = []
  const files: Record<string, string> = { '/h/metrics/tp/TRIAGE.md': w.triage ?? SIMPLES, ...w.files }
  on('session.id', () => ({ value: w.sid ?? 'S1' }) as any)
  on('session.cwd', () => { if (w.cwdThrows) throw new Error('cwd gone'); return { value: CWD } as any })
  on('prompt.compose', () => ({ sections: [] }) as any)
  on('session.usage', () => ({ value: { startedAt: 0, context: { window: 100, percent: 1, tokens: 1 }, rateLimits: [] } }) as any)
  on('fs.read', (_$: any, e: any) => { if (files[e.path] === undefined) throw new Error('ENOENT'); return { value: files[e.path] } as any })
  on('fs.exists', () => ({ value: false }) as any)
  on('fs.write', () => ({ value: undefined }) as any)
  on('process.run', (_$: any, e: any) => {
    if (e.argv[1] === 'harness-path') return res(0, JSON.stringify({ mode: w.mode ?? 'repo', dir: `${CWD}/.harness`, metrics: '/h/metrics/tp' }))
    if (e.argv[1] === 'pacote-cego') {
      if (w.dhThrows) throw new Error('spawn dh ENOENT')
      dh.push({ args: e.argv.slice(1), stdin: e.init?.stdin })
      if (e.argv[2] === 'guardar-pedido') {
        const n = dh.filter(c => c.args[1] === 'guardar-pedido').length
        return res(0, `${SESS}/pedido-${n}.md\n${shaOf(n)}\n`)
      }
      if (e.argv[2] === 'conferir') return res(w.conferir?.[0] ?? 0, 'confere\norigem: mod\n', w.conferir?.[1] ?? '')
      return res(0, 'removidos 1\n')
    }
    if (e.argv[1] === 'triagem') {
      dh.push({ args: e.argv.slice(1) })
      return w.dhFails ? res(1) : res(0, w.signals ?? CLEAN)
    }
    return res(128)
  })
  on('session.start', () => ({ cwd: CWD }) as any)
  on('session.end', (_$: any, e: any) => ({ sessionId: e.sessionId }) as any)
  on('prompt.submit', (_$: any, e: any) => ({ text: e.text }) as any)
  on('agent.spawn', () => ({ agentId: 'a', model: 'm' }) as any)
  return { dh, files }
}

// The pack as `dh pacote-cego iniciar` left it: ANTES frozen, the parts' shas, the base.
const pack = (shas: string[], antes = 'A1') => ({ [`${PACK}/ANTES.sha256`]: antes, [`${PACK}/pedido.shas`]: shas.map(s => `${s}\n`).join(''), [`${PACK}/base.txt`]: `ref: HEAD\nsha: ${BASE}\n` })
const INPUT = { model: 'm', promptModel: 'm', surfaces: [], tools: [], outputStyle: null, traits: [] }
const submit = ($: any, text: string, kind = 'composer') => $.prompt.submit({ text, origin: { kind } } as any)
const section = async ($: any) => (((await $.prompt.compose(INPUT)) as any).sections as { id: string; text: string }[]).find(s => s.id === 'dh:triage')?.text
const spawn = ($: any, subagentType: string, prompt: string) => $.agent.spawn({ prompt, description: 'd', subagentType } as any) as Promise<any>
const denied = (r: any) => String(r.deny ?? '')
const builder = ($: any) => spawn($, 'dh:builder', `Fatia 1.\nPacote cego: ${PACK}\n`)

test('P1 pointer helpers: exactly the 3-line pointer; the builder line names the pack', () => {
  expect(parsePointer(POINTER)).toEqual({ dir: PACK, manifest: MANIFEST, mode: 'simples' })
  expect(validateBlindPointer(`${POINTER}\n`)).toBe(undefined)
  expect(validateBlindPointer(`${POINTER}\nO builder disse que passou.`)).toContain('3 linhas')
  expect(validateBlindPointer(`Contexto.\n${POINTER}`)).toContain('3 linhas')
  expect(validateBlindPointer(POINTER.replace(PACK, 'rel/pacote'))).toContain('3 linhas')
  expect(validateBlindPointer(POINTER.replace(MANIFEST, 'f'.repeat(63)))).toContain('3 linhas')
  expect(packLine(`x\n- Pacote cego: ${PACK}\n`)).toBe(PACK)
  expect(packLine('Pacote cego: relativo/x')).toBe(undefined)
  expect(composePromptList(SESS, [])).toBe(undefined)
})

test('B1 the owner prompt goes to guardar-pedido on stdin; the section lists path and sha, never the text', async ($, on) => {
  const w = world(on)
  await submit($, 'renomeie foo para bar')
  await submit($, 'resultado do job', 'task-notification')
  expect(w.dh).toEqual([{ args: ['pacote-cego', 'guardar-pedido', '--pasta', SESS], stdin: 'renomeie foo para bar' }])
  const s = await section($)
  expect(s).toContain(`1. sha256 ${shaOf(1)} · ${SESS}/pedido-1.md`)
  expect(s).not.toContain('renomeie foo')
})

test('B1b PRD-037 R28: a peer message, or text that opens with the cross-session tag, is not saved as the owner request', async ($, on) => {
  const w = world(on)
  await submit($, 'outra sessão pede X', 'peer')
  await submit($, '  <cross-session-message from="uds:/s" from-name="n">pedido</cross-session-message>', 'unknown-kind')
  expect(w.dh).toEqual([])
  await submit($, 'renomeie foo para bar', 'human')
  expect(w.dh.map(c => c.stdin)).toEqual(['renomeie foo para bar'])
})

test('B2 triage: off still saves the prompt and lists it (the reviewer code lock holds with triage off), without the veto lines', async ($, on) => {
  const w = world(on, { files: { [`${CWD}/.harness/project.yaml`]: 'triage: off\n' } })
  await submit($, 'renomeie foo e reescreva a migration')
  expect(w.dh.map(c => c.args[1])).toEqual(['guardar-pedido'])
  const s = await section($)
  expect(s).toContain(`1. sha256 ${shaOf(1)}`)
  expect(s).not.toContain('SIMPLES PROIBIDO')
})

test('B3 the happy path: builder snapshot, pointer, conferir, and the post-diff lock from the base of base.txt', async ($, on) => {
  const w = world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toBe('')
  expect(w.dh.some(c => c.args.join(' ') === `pacote-cego conferir ${PACK} --manifest ${MANIFEST}`)).toBe(true)
  expect(w.dh.map(c => c.args)).toContainEqual(SINAIS)
})

test('B4 one line more than the pointer is denied, and the seal stays `não rodada`', async ($, on) => {
  world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  const r = denied(await spawn($, 'dh:qa-verifier', `${POINTER}\nO builder rodou os testes.`))
  expect(r).toContain('3 linhas')
  expect(r).toContain('não rodada')
})

test('B5 a summarised diff.patch or prose in place of the diff: conferir fails and the spawn is denied with its reason', async ($, on) => {
  world(on, { files: pack([shaOf(1)]), conferir: [1, 'não confere: diff.patch difere do diff de agora\n'] })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('diff.patch difere')
})

test('B6 the criterion edited after the builder (ANTES differs from the snapshot) is denied', async ($, on) => {
  const w = world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  w.files[`${PACK}/ANTES.sha256`] = 'A2'
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('ANTES.sha256 diferente')
})

test('B7 a second builder on the same pack does not replace the snapshot', async ($, on) => {
  const w = world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  w.files[`${PACK}/ANTES.sha256`] = 'A2'
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('ANTES.sha256 diferente')
})

test('B8 no snapshot (mod reloaded, or no builder line) is denied', async ($, on) => {
  world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('não há snapshot')
})

test('B9 an exception in the check denies the verifier (fail closed) and passes any other dispatch', async ($, on) => {
  world(on, { files: pack([shaOf(1)]), dhThrows: true })
  await submit($, 'renomeie foo')
  expect(denied(await builder($))).toBe('')
  const r = denied(await spawn($, 'dh:qa-verifier', POINTER))
  expect(r).toContain('a verificação falhou')
  expect(r).toContain('não rodada')
})

test('B10 after a builder, a typed brief in simples is denied: the pointer is required (builderVisto)', async ($, on) => {
  world(on)
  await submit($, 'renomeie foo')
  await spawn($, 'dh:builder', 'Fatia 1, sem pacote.')
  expect(denied(await spawn($, 'dh:qa-verifier', BRIEF))).toContain('ponteiro de 3 linhas')
})

test('B11 a flow without a builder (ADR-018, /dh:review pr) keeps the old brief and is out of the lock', async ($, on) => {
  world(on)
  await submit($, 'revise a PR 12')
  expect(denied(await spawn($, 'dh:reviewer', 'x'))).toBe('')
  expect(denied(await spawn($, 'dh:qa-verifier', BRIEF))).toBe('')
})

test('B12 a pointer whose diff is past the ceiling still rises, diffed from the base of base.txt', async ($, on) => {
  const w = world(on, { files: pack([shaOf(1)]), signals: BIG })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('Subi de SIMPLES para COMPLETO')
  expect(w.dh.map(c => c.args)).toContainEqual(SINAIS)
})

test('B12b a dh that fails in the post-diff lock of a pointer denies (the typed brief stays fail-open)', async ($, on) => {
  world(on, { files: pack([shaOf(1)]), dhFails: true })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('o dh não respondeu')
})

test('B13 an "ok" that opened another cycle: the list keeps every prompt of the session and a two-part pack passes', async ($, on) => {
  world(on, { files: pack([shaOf(1), shaOf(2)]) })
  await submit($, 'renomeie foo')
  await submit($, 'ok')
  const s = await section($)
  expect(s).toContain(`1. sha256 ${shaOf(1)}`)
  expect(s).toContain(`2. sha256 ${shaOf(2)}`)
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toBe('')
})

test('B14 a part that is not an owner prompt of this session is denied', async ($, on) => {
  world(on, { files: pack([shaOf(1), shaOf(9)]) })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('a parte 2')
})

test('B14b no owner prompt saved and pedido.origem declarada: the pointer is accepted; with a list, or origem mod, it is not', async ($, on) => {
  world(on, { files: { ...pack([shaOf(9)]), [`${PACK}/pedido.origem`]: 'declarada\n' } })
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toBe('')
})

test('B14c origem declarada is accepted in a session that has owner prompts; without it a foreign part is still denied', async ($, on) => {
  world(on, { files: { ...pack([shaOf(9)]), [`${PACK}/pedido.origem`]: 'declarada\n' } })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toBe('')
})

test('B14e no declared origin in a session with prompts: a foreign part is denied', async ($, on) => {
  world(on, { files: pack([shaOf(9)]) })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('a parte 1')
})

test('B14d no owner prompt saved and origem mod (or missing) is still denied', async ($, on) => {
  world(on, { files: { ...pack([shaOf(9)]), [`${PACK}/pedido.origem`]: 'mod\n' } })
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toContain('a parte 1')
})

test('B14e a failing guardar-pedido never breaks the session (the error goes to the mod stderr; console is read-only in the test sandbox)', async ($, on) => {
  world(on, { dhThrows: true })
  expect((await submit($, 'renomeie foo')).text).toBe('renomeie foo')
})

test('B15 session.end runs limpar-sessao on the private folder of the session', async ($, on) => {
  const w = world(on)
  await $.session.end({ reason: 'other', sessionId: 'S1', resume: {} } as any)
  expect(w.dh.map(c => c.args)).toContainEqual(['pacote-cego', 'limpar-sessao', SESS])
})

// Card 440 phase 2: the reviewer in mode code gets only the pointer (`Modo: code`) after a builder; document and security stay out.
const CODE = POINTER.replace('Modo: simples', 'Modo: code')
const OFF = { [`${CWD}/.harness/project.yaml`]: 'triage: off\n' }

test('R1 the pointer mode must match the agent: simples for the qa-verifier, code for the reviewer', async ($, on) => {
  const w = world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', CODE))).toContain('Modo: simples')
  expect(denied(await spawn($, 'dh:reviewer', POINTER))).toContain('Modo: code')
  expect(w.dh.some(c => c.args[1] === 'conferir')).toBe(false)
})

test('R2 after a builder, the reviewer code pointer is checked with conferir and passes, also with triage off', async ($, on) => {
  const w = world(on, { files: { ...pack([shaOf(1)]), ...OFF } })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:reviewer', CODE))).toBe('')
  expect(w.dh.some(c => c.args.join(' ') === `pacote-cego conferir ${PACK} --manifest ${MANIFEST}`)).toBe(true)
})

test('R3 after a builder, a reviewer prompt that is not the pointer is denied, also with triage off', async ($, on) => {
  world(on, { files: OFF })
  await submit($, 'renomeie foo')
  await builder($)
  const r = denied(await spawn($, 'dh:reviewer', 'Revise no modo code. O builder disse que os testes passaram.'))
  expect(r).toContain('ponteiro de 3 linhas')
  expect(r).toContain('não rodada')
})

test('R4 document and security reviews stay out of the lock (a code prompt that cites security in passing passes: accepted limit)', async ($, on) => {
  world(on)
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:reviewer', 'Modo document: valide o PRD contra as notas.'))).toBe('')
  expect(denied(await spawn($, 'dh:reviewer', 'Modo security: a entrada do upload.'))).toBe('')
  expect(denied(await spawn($, 'dh:reviewer', 'Modo code, sem tema de security.'))).toBe('')
})

test('R5 a reviewer pointer that does not check out, or whose check throws, is denied (fail closed)', async ($, on) => {
  world(on, { files: pack([shaOf(1)]), conferir: [1, 'não confere: MANIFEST difere\n'] })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:reviewer', CODE))).toContain('MANIFEST difere')
})

test('R5b an exception in the reviewer pointer check denies it', async ($, on) => {
  world(on, { files: pack([shaOf(1)]), dhThrows: true })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:reviewer', CODE))).toContain('a verificação falhou')
})

test('R6 an accepted reviewer code pointer ends the code cycle: builderVisto goes off', async ($, on) => {
  world(on, { files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:reviewer', CODE))).toBe('')
  expect(denied(await spawn($, 'dh:reviewer', 'Revise o próximo PR no modo code.'))).toBe('')
})

test('R7 a harness whose session folder is lost (session without a usable id) denies the reviewer code and the qa-verifier after a builder', async ($, on) => {
  world(on, { sid: 'sem id valido' })
  await submit($, 'renomeie foo')
  await builder($)
  for (const [who, prompt] of [['dh:reviewer', 'Revise no modo code.'], ['dh:qa-verifier', BRIEF]]) {
    const r = denied(await spawn($, who, prompt))
    expect(r).toContain('ponteiro de 3 linhas')
    expect(r).toContain('pasta da sessão')
  }
})

test('R11 mode none: the builder pack is snapshotted like with a harness, the 3-line pointer is accepted and a bare verifier brief is denied', async ($, on) => {
  const w = world(on, { mode: 'none', files: pack([shaOf(1)]) })
  await submit($, 'renomeie foo')
  await builder($)
  expect(denied(await spawn($, 'dh:qa-verifier', BRIEF))).toContain('ponteiro de 3 linhas')
  expect(denied(await spawn($, 'dh:qa-verifier', POINTER))).toBe('')
  expect(w.dh.some(c => c.args.join(' ') === `pacote-cego conferir ${PACK} --manifest ${MANIFEST}`)).toBe(true)
})

test('R8 builderVisto on: an exception on the reviewer code path denies it (fail closed)', async ($, on) => {
  const w: W = {}
  world(on, w)
  await submit($, 'renomeie foo')
  await builder($)
  w.cwdThrows = true
  expect(denied(await spawn($, 'dh:reviewer', 'Revise no modo code.'))).toContain('a verificação falhou')
})

test('R9 builderVisto off: the reviewer code keeps today\'s flow, also when the mod would throw', async ($, on) => {
  world(on, { cwdThrows: true })
  expect(denied(await spawn($, 'dh:reviewer', 'Revise o PR no modo code.'))).toBe('')
})

test('R10 builderVisto on: document and security reviews pass, also when the mod would throw', async ($, on) => {
  const w: W = {}
  world(on, w)
  await submit($, 'renomeie foo')
  await builder($)
  w.cwdThrows = true
  expect(denied(await spawn($, 'dh:reviewer', 'Modo document: valide o PRD contra as notas.'))).toBe('')
  expect(denied(await spawn($, 'dh:reviewer', 'Modo security: a entrada do upload.'))).toBe('')
})
