import {
  agentName, briefBase, composeTriageSection, diffSignals, freshTriage, levelInForce, lockFromDiff, startCycle, validateBlindBrief,
  type Io, type TriageRow,
} from './triage.ts'

// Card 440 (ADR-020): the state and the decisions of the triage lock, behind panel.ts. `$` never crosses an import, so
// panel.ts hands in closures (TriageIo). Fail open everywhere but the blind brief when the level is undecidable.

// ponytail: module-level state; a mod reload resets it (current session only), like `dirty` in panel.ts.
const state = freshTriage()

export type TriageIo = Io & { setting(): Promise<'on' | 'off'>; row(): Promise<TriageRow | undefined>; root: string }

// A prompt of the owner starts a new request cycle. A background-task notification is not a new request.
// ponytail: an approval reply mid-cycle also starts a cycle, so a forced "simples" is forgotten with it and the diff then
// raises on the vetoes the owner had accepted (more verification, never less).
export function triageSubmit(text: string, originKind: unknown, at: number): void {
  if (originKind !== 'task-notification') startCycle(state, text, at)
}

export async function triageSection(setting: () => Promise<'on' | 'off'>): Promise<{ id: string; text: string; scope: 'session' } | undefined> {
  const text = composeTriageSection(state.vetoes, state.force)
  return text && (await setting()) === 'on' ? { id: 'dh:triage', text, scope: 'session' } : undefined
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

// A deny reason for a qa-verifier spawn, or undefined (not a qa-verifier, level completo, brief and diff fine). `io` is built only
// for a qa-verifier, since it resolves the harness.
export async function triageSpawn(subagentType: unknown, prompt: unknown, io: () => Promise<TriageIo>): Promise<string | undefined> {
  if (agentName(subagentType) !== 'qa-verifier') return undefined
  const t = await io()
  state.setting = await t.setting()
  const lvl = levelInForce(state, await t.row())
  if (lvl.level !== 'simples') return undefined
  const bad = validateBlindBrief(prompt)
  if (bad) return brief(bad, lvl.presumed)
  const base = briefBase(prompt)
  const sig = base ? await diffSignals(base, t.root, t) : undefined
  const lock = sig && lockFromDiff(sig, lvl.accepted)
  if (!lock?.rises) return undefined
  state.lockRose = true
  return rise(lock.reasons)
}
