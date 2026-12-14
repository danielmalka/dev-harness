import {
  agentName, briefBase, composePromptList, composeTriageSection, freshTriage, levelInForce, lockFromSignals, looksPointer, packLine,
  parsePointer, startCycle, validateBlindBrief, validateBlindPointer, verifyPack, type Io, type SavedPrompt, type TriageRow, type Veto,
} from './triage.ts'

// Card 440 (ADR-020): the state and the decisions of the triage lock, behind panel.ts. `$` never crosses an import, so
// panel.ts hands in closures (TriageIo). Fail open everywhere but the blind brief when the level is undecidable.

// ponytail: module-level state; a mod reload resets it (current session only), like `dirty` in panel.ts.
const state = freshTriage()
// Card 440 phase 1 (blind pack). Session facts a new cycle does not reset: a builder was dispatched (the pointer is then required
// in simples), the ANTES.sha256 read at each builder dispatch (one per pack folder, never replaced, never on disk: decision 6),
// and the owner's prompts saved per private session folder.
const blind = { builderSeen: false, snapshots: new Map<string, string>(), prompts: new Map<string, SavedPrompt[]>() }

export type DhRun = (args: string[], stdin?: string) => Promise<{ code: number; out: string; err: string }>
// sessionDir: the private folder of the session (prompts and packs), undefined when there is no harness or no session id.
// harness: a harness is resolved (mode repo or global); without one the blind pack lock does not apply (seal `não rodada`).
export type TriageIo = Io & { setting(): Promise<'on' | 'off'>; row(): Promise<TriageRow | undefined>; root: string; dh: DhRun; sessionDir?: string; harness: boolean }

// A new session in this mod instance: the session facts of the blind pack start over (snapshots stay keyed by folder).
export function triageSessionStart(): void {
  blind.builderSeen = false
  blind.prompts.clear()
}

// The owner's prompt goes to a private file (600 in a 700 folder outside the repo, by `dh pacote-cego guardar-pedido`), and its
// path and sha join the session list. Nothing is saved without a harness; with triage off it is, since the reviewer code lock
// holds there too (phase 2). Fail open: no file, no list line.
export async function triageSave(text: string, originKind: unknown, io: () => Promise<TriageIo>): Promise<void> {
  if (!isOwnerPrompt(text, originKind)) return
  const t = await io()
  if (!t.sessionDir) return
  const r = await t.dh(['pacote-cego', 'guardar-pedido', '--pasta', t.sessionDir], text)
  const [path = '', sha = ''] = r.out.trim().split('\n')
  if (r.code !== 0 || !/^[0-9a-f]{64}$/.test(sha) || !path.startsWith(t.sessionDir)) return
  const list = blind.prompts.get(t.sessionDir) ?? []
  blind.prompts.set(t.sessionDir, [...list, { sha, path }])
}

// PRD-037 R28: only text the owner typed opens a cycle, forces a level and is saved as the request. A background-task
// notification and a message of another session are not it. origin.kind `peer` is read from the session transcript, not
// proven on the mod's prompt.submit event, so the text prefix of a cross-session message is the fallback (the transcript
// puts a header line before the tag).
const NOT_OWNER_KIND = new Set(['task-notification', 'peer'])
const CROSS_SESSION = /^\s*(?:Another Claude session sent a message:\s*)?<cross-session-message/
export const isOwnerPrompt = (text: unknown, kind: unknown): boolean => !NOT_OWNER_KIND.has(String(kind)) && !CROSS_SESSION.test(String(text ?? ''))

// A prompt of the owner starts a new request cycle.
// ponytail: an approval reply mid-cycle also starts a cycle, so a forced "simples" is forgotten with it and the diff then
// raises on the vetoes the owner had accepted (more verification, never less).
export function triageSubmit(text: string, originKind: unknown, at: number): void {
  if (isOwnerPrompt(text, originKind)) startCycle(state, text, at)
}

export async function triageSection(setting: () => Promise<'on' | 'off'>, sessionDir: () => Promise<string | undefined>): Promise<{ id: string; text: string; scope: 'session' } | undefined> {
  const dir = blind.prompts.size ? await sessionDir() : undefined
  const vetoes = (await setting()) === 'on' ? composeTriageSection(state.vetoes, state.force) : undefined
  const parts = [vetoes, dir ? composePromptList(dir, blind.prompts.get(dir) ?? []) : undefined].filter(Boolean)
  return parts.length ? { id: 'dh:triage', text: parts.join('\n\n'), scope: 'session' } : undefined
}

// The agents only the completo flow dispatches are noted once started, so a later qa-verifier of the cycle is a completo's.
export function triageNote(subagentType: unknown): void {
  state.dispatched.add(agentName(subagentType))
}

const SECTIONS = '`## Pedido original`, `## Critério de aceite`, `## Base` e `## Diff`'
const brief = (why: string, presumed: boolean) =>
  `dev-harness: o qa-verifier ${presumed ? 'foi despachado sem nível decidido (o mod presume SIMPLES)' : 'é de uma tarefa SIMPLES (verificador cego)'} e o brief não serve: ${why}. ` +
  `Duas saídas: (1) mande o brief com as quatro seções ${SECTIONS}, sem relato do builder, plano nem raciocínio; ` +
  `(2) se a tarefa é de outro nível, grave a linha no TRIAGE.md (campo \`metrics\` de \`dh harness-path --json\`) antes de despachar e despache de novo.`
const rise = (reasons: string[]) =>
  `dev-harness: Subi de SIMPLES para COMPLETO: ${reasons.join('; ')}. O selo "verificado" do simples está bloqueado e o nível não desce. ` +
  'Escreva a linha "Subi de SIMPLES para COMPLETO: ..." para o dono, despache o reviewer e depois o qa-verifier do fluxo completo.'

const SEAL = 'O selo da conferência fica `não rodada` com este motivo; nunca vira "verificado".'
// With a harness but without the session folder (a session without id) no pointer can check out; it still denies, as a lost snapshot does.
const needPointer = (who: string, sessionDir: string | undefined) => `dev-harness: houve builder nesta sessão: ${who} recebe só o ponteiro de 3 linhas do pacote cego ` +
  '(`dh pacote-cego iniciar` antes do builder, `fechar` depois; skill `triage`), nunca um brief digitado. ' +
  (sessionDir ? '' : 'Falta a pasta da sessão do mod (sessão sem id): nenhum ponteiro confere; recomece numa sessão nova com um builder novo. ') + SEAL
const MODE: Record<string, 'simples' | 'code'> = { 'qa-verifier': 'simples', reviewer: 'code' }
// The reviewer in mode document or security reviews no builder diff (phase 2). shortcut: a word match, so a code prompt that cites
// "security" in passing passes; upgrade if the pilot shows it.
const notCode = (prompt: unknown) => /\b(document|security)\b/i.test(String(prompt ?? ''))
// An exception in the check denies (fail closed): the verifier, a pointer, and the reviewer code after a builder; any other passes.
export const triageClosed = (subagentType: unknown, prompt: unknown) => {
  const name = agentName(subagentType)
  return name === 'qa-verifier' || (name === 'reviewer' && (looksPointer(prompt) || (blind.builderSeen && !notCode(prompt))))
}
const packBad = (why: string) => `dev-harness: o pacote cego não confere: ${why}. ${SEAL} ` +
  'Monte de novo pelo dh (`dh pacote-cego fechar <dir>` no mesmo pacote), sem reescrever nada à mão; sem snapshot, um ciclo novo com builder novo recomeça do `iniciar`.'
// panel.ts turns any exception of the check into this deny for the verifier (fail closed, card 440).
export const triageError = (err: unknown) => packBad(`a verificação falhou (${String((err as Error)?.message ?? err).split('\n')[0]})`)

// The signals come from `dh triagem depois --sinais <base>` (read-only; the lists are Go's, ADR-022). strict (a pointer): a `dh` that
// does not answer denies, as any failure of the pack check; the typed brief stays fail-open.
async function rises(base: string | undefined, t: TriageIo, accepted: Veto[], strict = false): Promise<string | undefined> {
  const r = base ? await t.dh(['triagem', 'depois', '--sinais', base]) : undefined
  const lock = r?.code === 0 ? lockFromSignals(r.out, accepted) : undefined
  if (!lock && strict) return packBad('o dh não respondeu à trava pós-diff')
  if (!lock?.rises) return undefined
  state.lockRose = true
  return rise(lock.reasons)
}

// A deny reason for the spawn, or undefined. A builder dispatch is noted and its pack snapshotted. A pointer is always verified, and
// its `Modo:` must be the agent's (simples: qa-verifier; code: reviewer). After a builder, in a session whose prompts the mod saves,
// the pointer is required for the reviewer outside document and security, and for the qa-verifier in simples; else the qa-verifier
// in simples gets the four-section brief. `io` is built only for these two, since it resolves the harness.
export async function triageSpawn(subagentType: unknown, prompt: unknown, io: () => Promise<TriageIo>): Promise<string | undefined> {
  const name = agentName(subagentType)
  if (name === 'builder') {
    blind.builderSeen = true // set before io: an exception keeps the lock on (fail closed)
    const t = await io()
    if (!t.harness) { blind.builderSeen = false; return undefined } // no harness: no lock, the seal stays `não rodada`
    const dir = packLine(prompt)
    if (dir && !blind.snapshots.has(dir)) {
      const antes = await t.read(`${dir}/ANTES.sha256`)
      if (antes !== undefined) blind.snapshots.set(dir, antes)
    }
    return undefined
  }
  const mode = MODE[name]
  if (!mode || (name === 'reviewer' && !looksPointer(prompt) && (!blind.builderSeen || notCode(prompt)))) return undefined
  const t = await io()
  if (looksPointer(prompt)) {
    const bad = validateBlindPointer(prompt)
    const p = parsePointer(prompt)
    if (bad || !p) return packBad(bad ?? '')
    if (p.mode !== mode) return packBad(`o ponteiro diz "Modo: ${p.mode}", e o ${name} recebe "Modo: ${mode}"`)
    const session = new Set((t.sessionDir ? blind.prompts.get(t.sessionDir) ?? [] : []).map(x => x.sha))
    const v = await verifyPack(p, blind.snapshots.get(p.dir), session, { read: t.read, dh: args => t.dh(args) })
    if (v.why) return packBad(v.why)
    if (name === 'reviewer') { blind.builderSeen = false; return undefined } // the code review closes the code cycle
    state.setting = await t.setting()
    const lvl = levelInForce(state, await t.row())
    return lvl.level === 'simples' ? rises(v.base, t, lvl.accepted, true) : undefined
  }
  if (name === 'reviewer') return needPointer('o reviewer `code`', t.sessionDir)
  state.setting = await t.setting()
  const lvl = levelInForce(state, await t.row())
  if (lvl.level !== 'simples') return undefined
  if (blind.builderSeen) return needPointer('o qa-verifier da tarefa SIMPLES', t.sessionDir)
  const bad = validateBlindBrief(prompt)
  if (bad) return brief(bad, lvl.presumed)
  return rises(briefBase(prompt), t, lvl.accepted)
}
