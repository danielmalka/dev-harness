import type { EngineInterface, Register } from 'claude-code'
import { denyCuratorShell, denySpawn, forceCuratorModel, guardFile, homeFrom, noteSpawn, resolvePath, warnThenNext } from './runtime-guard.ts'
import { applyEvent, iso, limitsFrom, type Ev, type Limits, type Snap } from './snapshot-writer.ts'
import { driftMessage, findDrift, statusValue } from './status-drift.ts'
import {
  COMMIT, commandDir, commandDirs, deniesAiMention, dhArgv, gateAt, type Harness, harnessArgv, HARNESS_SECTION, harnessText, isGateCommand,
  isHarnessPath, MSG, native, parseGateCommands, parseHarness, taskStatus,
} from './lib/gate.ts'
import { ASK_MSG, GH_MSG, cloneAsk, ghDenied } from './lib/gh-guard.ts'
import { isTesterType, navVerdict, outputPathDenied, skillVerdict, testerWriteDenied, UNVERIFIED_MSG } from './lib/tester-guard.ts'
import { triagemDenied } from './lib/triagem-guard.ts'
import { lastTriageRow, readTriageSetting } from './lib/triage.ts'
import {
  triageClosed, triageError, triageNote, triageSave, triageSection, triageSessionStart, triageSpawn, triageSubmit, type DhRun, type TriageIo,
} from './lib/triage-wire.ts'
export { commandDir, commandDirs, deniesAiMention, harnessArgv, HARNESS_SECTION, harnessText, isGateCommand, isHarnessPath, native, parseGateCommands, parseHarness, resolvePath, taskStatus }

// ponytail: module-level state; a mod reload resets the gate (current session only).
// Absolute paths edited since the last green gate of their repository.
const dirty = new Set<string>()
// PRD-027 R4: agentId -> subagentType from agent.spawn; the gh/git push guard reads it.
const agentTypes = new Map<string, string>()
const inside = (f: string, root: string) => f === root || f.startsWith(root === '/' ? '/' : `${root}/`)

async function home($: EngineInterface): Promise<string> {
  try { return (await $.env.get('HOME')) ?? '' } catch { return '' }
}

// Repository root of `dir` from git; `dir` itself when git does not answer.
async function repoRoot($: EngineInterface, dir: string): Promise<string> {
  try {
    const r = await $.process.run(['git', '-C', native(dir), 'rev-parse', '--show-toplevel'], { timeoutMs: 2_000 })
    const top = r.exitCode === 0 ? r.stdout.trim() : ''
    return /^(\/|[A-Za-z]:)/.test(top) ? resolvePath('/', top) : dir
  } catch {
    return dir
  }
}

async function rootOf($: EngineInterface, command: string, at?: number): Promise<string> {
  return repoRoot($, commandDir(command, await $.session.cwd(), await home($), at))
}

// <home> by the ADR-007 rule, plus the user home for `~`; literal names so `claude plugin validate` lists them.
async function homes($: EngineInterface): Promise<{ home: string; user: string; cwd: string }> {
  try {
    const cwd = await $.session.cwd().catch(() => '/')
    const dh = await $.env.get('DH_HOME'), hm = await $.env.get('HOME'), up = await $.env.get('USERPROFILE')
    return { home: homeFrom(dh, hm, up, cwd), user: hm || up || '', cwd }
  } catch {
    return { home: '', user: '', cwd: '/' }
  }
}

// SEC-042 S1/S2: a tester call to playwright that must be denied (the message), else undefined. `inputs` are the objects to judge:
// at tool.call the event itself (the engine flattens the input into it) and its `input`; at tool.check the nested `input`, where
// an input key cannot overwrite the engine's own `tool` and `agentId`. An error while judging fails CLOSED for a tester (it may
// only write under `evidence/`); any other agent and the main session fail open (ADR-005).
async function testerDenied($: EngineInterface, e: any, inputs: unknown[]): Promise<string | undefined> {
  if (!e.agentId || !isTesterType(agentTypes.get(e.agentId)) || typeof e.tool !== 'string') return undefined
  // Skill: any object that names another skill (or none) denies; a decoy `input: {}` cannot hide it.
  if (e.tool === 'Skill') {
    const objs = inputs.filter(i => typeof i === 'object' && i !== null)
    return (objs.length ? objs : [{}]).map(x => skillVerdict(e.tool, x)).find(Boolean)
  }
  if (!e.tool.startsWith('mcp__playwright__')) return undefined
  try {
    const { cwd } = await homes($)
    // The MCP server drops unknown keys: judge the event AND its `input`, so a decoy `input: {}` cannot hide a real `filename` or `url`.
    const root = await harnessDir($, cwd)
    for (const x of inputs.filter(i => typeof i === 'object' && i !== null)) {
      const w = await outputPathDenied(e.tool, x, root, p => $.fs.stat(p, { resolve: true }))
      if (w) return w
      const v = navVerdict(e.tool, x)
      if (v?.decision === 'deny') return v.reason
    }
    return undefined
  } catch {
    return UNVERIFIED_MSG
  }
}

// R8: <home> is read here and passed in; guardFile cannot take $ across the import.
async function guardWrite($: EngineInterface, e: any, next: any): Promise<any> {
  const { home, user, cwd } = await homes($)
  // SEC-042 S1: the tester writes only under <harness dir>/tasks/<id>/evidence/ (real path); other agents and the main session are untouched.
  // An error inside the lock denies a tester (closed, like testerDenied) and lets any other call through (ADR-005); an agent id the mod never saw spawn is no tester (P1).
  const out = e.agentId && isTesterType(agentTypes.get(e.agentId))
    ? await (async () => testerWriteDenied(await harnessDir($, cwd), e.file_path, cwd, user, p => $.fs.stat(p, { resolve: true })))().catch(() => UNVERIFIED_MSG)
    : undefined
  if (out) return { deny: out }
  return guardFile(home, e, async (x: typeof e) => markDirty($, await warnThenNext($, x, home, cwd, next), x), cwd, user)
}

// R20: `dh harness-path --json <dir>`, the only resolver (R2: the mod never reads the global registry file).
// undefined = dh failed (missing binary, exit != 0, bad JSON, timeout).
const harnesses = new Map<string, Harness | undefined>()

async function resolveHarness($: EngineInterface, dir: string): Promise<Harness | undefined> {
  try {
    const argv = harnessArgv($.plugin.root, dir)
    if (!argv) return undefined
    const r = await $.process.run(argv, { timeoutMs: 2_000 })
    return r.exitCode === 0 ? parseHarness(r.stdout) : undefined
  } catch {
    return undefined // fail open
  }
}

// Cached per directory. repo/global stick for the session; none and failures are dropped by every
// prompt.compose (so /dh:setup or dh link apply without a restart) and re-resolved on the next read.
// ponytail: readers between two composes reuse a none/failed answer, so a gate never spawns dh per call.
// Resolved from the repository root (as the commit gate does), so a session opened in a subfolder
// finds its repo's harness; a non-git dir resolves as itself. Roots are cached per directory.
// ponytail: a `git init` mid-session is not seen for a dir already cached as non-git.
const roots = new Map<string, string>()
async function rootFor($: EngineInterface, dir: string): Promise<string> {
  const key = resolvePath('/', dir)
  let root = roots.get(key)
  if (root === undefined) roots.set(key, root = await repoRoot($, key))
  return root
}

async function harnessOf($: EngineInterface, dir: string): Promise<{ root: string; h: Harness | undefined }> {
  const root = await rootFor($, dir)
  if (!harnesses.has(root)) harnesses.set(root, await resolveHarness($, root))
  return { root, h: harnesses.get(root) }
}

// The folder holding project.yaml, tasks/ and prd/ for `dir`: the resolved one, else `<dir>/.harness` when it exists, else `<root>/.harness`.
async function harnessDir($: EngineInterface, dir: string): Promise<string> {
  try {
    const { root, h } = await harnessOf($, dir)
    if (h && h.mode !== 'none') return h.dir
    // 0.20.0 read `<cwd>/.harness`; keep it when that folder exists below the git toplevel.
    const own = `${dir}/.harness`
    return (await $.fs.exists(own).catch(() => false)) ? own : `${native(root)}/.harness`
  } catch {
    return `${dir}/.harness`
  }
}

async function composeSection($: EngineInterface): Promise<{ id: string; text: string; scope: 'session' } | undefined> {
  for (const [k, v] of harnesses) if (!v || v.mode === 'none') harnesses.delete(k)
  const { h } = await harnessOf($, await $.session.cwd())
  return h ? { id: HARNESS_SECTION, text: harnessText(h), scope: 'session' } : undefined
}

async function readProject($: EngineInterface, root?: string): Promise<{ gates: string[]; triage: 'on' | 'off' }> {
  try {
    const y = await $.fs.read(`${await harnessDir($, root ?? await $.session.cwd())}/project.yaml`) as string
    return { gates: parseGateCommands(y), triage: readTriageSetting(y) }
  } catch {
    return { gates: [], triage: 'on' }
  }
}

// Card 440 phase 1: the private folder of the session (the owner's prompts and the blind packs), under the system temp folder,
// or undefined without a usable session id. `dh pacote-cego guardar-pedido` creates it 700 and refuses it inside the repo.
async function sessionDirOf($: EngineInterface, sid?: string): Promise<string | undefined> {
  const id = sid ?? await $.session.id().catch(() => undefined)
  if (typeof id !== 'string' || !/^[A-Za-z0-9_-]{1,128}$/.test(id)) return undefined
  const tmp = String((await $.env.get('TMPDIR')) || (await $.env.get('TMP')) || (await $.env.get('TEMP')) || '/tmp').replace(/\\/g, '/').replace(/\/+$/, '')
  return /^(\/|[A-Za-z]:\/)/.test(tmp) ? `${native(tmp)}/dh-pacote-cego/sessao-${id}` : undefined
}

// The plugin's own `dh` (never the PATH one), in `cwd`; a refused argv or a spawn failure is exit -1.
const dhRun = ($: EngineInterface, cwd: string, timeoutMs = 5_000): DhRun => async (args, stdin) => {
  const argv = dhArgv($.plugin.root, args)
  if (!argv) return { code: -1, out: '', err: 'argv recusado' }
  const r = await $.process.run(argv, { cwd, timeoutMs, ...(stdin === undefined ? {} : { stdin }) })
  return { code: r.exitCode ?? -1, out: r.stdout, err: r.stderr }
}

// session.end: the whole private folder goes (prompts and packs), within the 1.5s budget.
async function cleanSession($: EngineInterface, sid?: string): Promise<void> {
  const dir = await sessionDirOf($, sid)
  if (dir) await dhRun($, '/', 1_000)(['pacote-cego', 'limpar-sessao', dir])
}

// Card 440: what the triage lock reads, as closures (`$` does not cross an import). The harness, the TRIAGE.md and the diff
// are those of the verifier's cwd, else the session's; every read fails open.
async function triageIo($: EngineInterface, cwd?: string): Promise<TriageIo> {
  const { root, h } = await harnessOf($, cwd ?? await $.session.cwd())
  const rootDir = native(root)
  return {
    root: rootDir,
    dh: dhRun($, rootDir),
    sessionDir: await sessionDirOf($),
    setting: async () => (await readProject($, rootDir)).triage,
    row: async () => {
      if (!h?.metrics) return undefined
      try { return lastTriageRow(await $.fs.read(`${h.metrics}/TRIAGE.md`) as string) } catch { return undefined } // no file yet = undecidable
    },
    read: async p => { try { return await $.fs.read(p) as string } catch { return undefined } }, // unreadable = undefined, which the pack checks treat as a mismatch, never fail-open
  }
}

// R20: fail-open on any read error; no tickets (or no readable PRDs) means no drift.
async function driftNow($: EngineInterface, cwd: string): Promise<ReturnType<typeof findDrift>> {
  try {
    const hdir = await harnessDir($, cwd)
    const tickets: { id: string; md: string }[] = []
    for (const entry of await $.fs.list(`${hdir}/tasks`)) {
      const file = `${hdir}/tasks/${entry.name}/TASK.md`
      if (entry.kind === 'dir' && (await $.fs.exists(file))) tickets.push({ id: entry.name, md: await $.fs.read(file) as string })
    }
    if (!tickets.length) return []
    const prds = new Map<string, string>()
    for (const dir of [`${cwd}/docs/prd`, `${hdir}/prd`]) {
      try {
        for (const f of (await $.fs.list(dir)).sort((a, b) => (a.name < b.name ? -1 : 1))) {
          const id = /^(PRD-\d+)/.exec(f.name)?.[1]
          if (!id || f.kind !== 'file' || !f.name.endsWith('.md') || f.name.endsWith('.review.md') || prds.has(id)) continue
          prds.set(id, statusValue(await $.fs.read(`${dir}/${f.name}`) as string))
        }
      } catch { /* directory absent */ }
    }
    return findDrift(tickets, prds, taskStatus)
  } catch {
    return []
  }
}

// PRD-027: the gh/git push deny for a shell-command call of any tool (Bash, Monitor, PowerShell).
async function guardGh($: EngineInterface, command: string, agentId?: string, unreadable = false, powershell = false): Promise<string | undefined> {
  const gh = ghDenied(command, agentId, agentId ? agentTypes.get(agentId) : undefined, unreadable, powershell)
  return gh ? GH_MSG(gh.verb, gh.unknown) : triagemDenied(command, agentId) // PRD-037 R19
}

// The AI-mention deny is opt-in (`ai_mention_guard` in <home>/config.yaml); a dh that does not answer means no deny.
async function aiGuardOn($: EngineInterface, cwd: string): Promise<boolean> {
  try {
    const r = await dhRun($, cwd)(['config', '--json'])
    return r.code === 0 && JSON.parse(r.out).ai_mention_guard === 'on'
  } catch {
    return false
  }
}

async function guardBash($: EngineInterface, command: string, agentId?: string): Promise<string | undefined> {
  const ghMsg = await guardGh($, command, agentId)
  if (ghMsg) return ghMsg
  const aiHit = deniesAiMention(command)
  const commit = COMMIT.exec(command)
  if (!aiHit && !commit) return undefined
  // The commit's repository, not the session's, decides the gate and the drift check.
  const root = commit ? await rootOf($, command, commit.index) : await $.session.cwd()
  if (aiHit && await aiGuardOn($, native(root))) return MSG.ai
  if (!commit) return undefined
  const { gates } = await readProject($, native(root))
  if ([...dirty].some(f => inside(f, root))) return MSG.gate(gates.length ? gates.join(' && ') : MSG.gateDefault)
  const drift = await driftNow($, native(root))
  return drift.length ? driftMessage(drift, native(root)) : undefined
}

// Card 380: a gate clears the repository it runs in, by the project.yaml of the dir it runs in (harnessDir: the
// repo's harness, or <dir>/.harness below the toplevel), not the session's: an OpenBot session opens outside
// the repo. Only repos the command enters that hold dirty files are read; their roots come from the per-dir
// cache, so a plain Bash spawns no git once warm.
// ponytail: the first hit of a repo's gates decides (as before); a later run of the same gate in it does not count.
async function clearGate($: EngineInterface, command: string): Promise<void> {
  const cwd = await $.session.cwd(), hm = await home($)
  for (const dir of commandDirs(command, cwd, hm)) {
    const root = await rootFor($, dir)
    if (![...dirty].some(f => inside(f, root))) continue
    const at = gateAt(command, (await readProject($, native(dir))).gates)
    if (at >= 0 && await rootFor($, commandDir(command, cwd, hm, at)) === root) for (const f of dirty) if (inside(f, root)) dirty.delete(f)
  }
}

async function markDirty<R extends { deny?: unknown; isError?: boolean }>($: EngineInterface, r: R, e: any): Promise<R> {
  const p = e.file_path ?? e.notebook_path
  if (r.deny === undefined && r.isError !== true && p && !isHarnessPath(p, (await homes($)).home)) {
    dirty.add(resolvePath(await $.session.cwd().catch(() => '/'), String(p)))
  }
  return r
}

// BUG-001 snapshot writer (engine events, no classic.*): per-session file, serialized writes.
const SAFE_ID = /^[\w-]{1,128}$/
const BEAT_MS = 30_000
const JOB_MS = 2_000
const END_MS = 1_000 // session.end's whole budget is 1.5s: wait at most this long for the close write

// ponytail: module-level state; a mod reload resets it (current session only).
let chain: Promise<unknown> = Promise.resolve()
let beatSession = ''
let beat: { cancel: () => void } | undefined
const SKIP_LIMIT = 3
const closedHere = new Set<string>() // ids this module instance closed via session.end: a late record must not reopen them
const skips = new Map<string, number>() // consecutive skipped writes per session (unparseable file)

// R10: <home>/sessions, <home> by the ADR-007 rule (DH_HOME is the only control); '' when no home is known.
// $.fs.write creates missing parent directories (engine type doc), so a clean machine needs no `dh` call first.
async function snapshotDir($: EngineInterface): Promise<string> {
  return sessionsDir(homeFrom(await $.env.get('DH_HOME'), await $.env.get('HOME'), await $.env.get('USERPROFILE'), await $.session.cwd().catch(() => '/')))
}

// Pure, for the test (card 373): homeFrom's `/C:/…` becomes the engine's `C:/…`; a POSIX home stays as it is.
export const sessionsDir = (home: string): string => home ? `${native(home)}/sessions` : ''

// {} when the file does not exist; undefined when it exists but cannot be read or parsed (the caller skips the write).
async function readPrev($: EngineInterface, path: string): Promise<Snap | undefined> {
  try {
    if (!(await $.fs.exists(path))) return {}
    const o = JSON.parse(await $.fs.read(path) as string)
    return o && typeof o === 'object' && !Array.isArray(o) ? o : undefined
  } catch {
    return undefined
  }
}

// A hung fs/usage call must never hold the session: each serialized job gets 2s.
function withTimeout<T>($: EngineInterface, p: Promise<T>): Promise<T> {
  let t: { cancel: () => void } | undefined
  const limit = new Promise<never>((_, reject) => { t = $.clock.after(JOB_MS, () => reject(new Error('snapshot job timed out'))) })
  return Promise.race([p, limit]).finally(() => t?.cancel())
}

async function usageLimits($: EngineInterface): Promise<Limits | undefined> {
  try { return limitsFrom((await $.session.usage()).rateLimits) } catch { return undefined } // no usage: keep previous
}

async function touch($: EngineInterface): Promise<void> {
  const id = beatSession
  const dir = await snapshotDir($)
  if (!id || !dir) return
  const path = `${dir}/${id}.json`
  const prev = await readPrev($, path)
  const limits = await usageLimits($) // a limit's age must reflect when it was measured
  const now = iso(await $.clock.now())
  // Re-checked after the last await, inside the serialized job: an ended session is never resurrected.
  if (!prev || beatSession !== id || !prev.session_id || prev.state === 'closed') return
  await $.fs.write(path, JSON.stringify({ ...prev, updated_at: now, ...(limits ? { rate_limits: limits } : {}) }, null, 2) + '\n')
}

async function write($: EngineInterface, name: string, e: Ev): Promise<void> {
  if (!SAFE_ID.test(String(e.session_id ?? ''))) return
  {
    const dir = await snapshotDir($)
    if (!dir) return
    const path = `${dir}/${e.session_id}.json`
    const limits = await usageLimits($)
    let prev = await readPrev($, path)
    if (!prev) {
      // exists but unreadable/partial: do not overwrite what another writer is mid-way through,
      // unless it stays unparseable for SKIP_LIMIT writes in a row (then it is corrupt, not partial)
      const n = (skips.get(e.session_id) ?? 0) + 1
      if (n < SKIP_LIMIT) { skips.set(e.session_id, n); return }
      prev = {}
    }
    skips.delete(e.session_id)
    // A late record of a session this instance ended never reopens it. A SessionStart or a prompt (always
    // user-initiated, e.g. an in-process /resume of the same id) lifts the mark; the file's own state is no signal.
    if (name === 'SessionStart' || name === 'UserPromptSubmit') closedHere.delete(e.session_id)
    else if (name !== 'SessionEnd' && closedHere.has(e.session_id)) return
    const now = iso(await $.clock.now())
    const next = applyEvent(prev, name, e, now, limits)
    if (!next) return
    // After /clear or a resume the process continues under a new id and no session.start fires:
    // fill what only that event would have written, so a reader of the snapshot can attribute the file to a project.
    if (name !== 'SessionEnd') {
      if (!next.cwd) { const c = await $.session.cwd().catch(() => undefined); if (typeof c === 'string' && c) next.cwd = c }
      if (!next.model?.id) { const m = await $.session.model().catch(() => undefined); if (typeof m === 'string' && m) next.model = { ...(next.model ?? {}), id: m } }
      next.started_at ||= now
    }
    await $.fs.write(path, JSON.stringify(next, null, 2) + '\n')
    if (name !== 'SessionEnd') {
      beatSession = e.session_id
      beat ??= $.clock.every(BEAT_MS, () => { chain = chain.then(() => withTimeout($, touch($))).catch(() => undefined) })
    }
  }
}

// Events are serialized so two quick hooks never read-modify-write the same file out of order.
// A failed write is silent: a snapshot is a convenience, never a reason to disturb the session.
// The session id is read when the event happens, before queueing, so a late record never lands on the next id.
async function record($: EngineInterface, name: string, e0: Ev): Promise<void> {
  const e: Ev = { ...e0, session_id: e0.session_id ?? await $.session.id().catch(() => undefined) }
  const job = chain.then(() => withTimeout($, write($, name, e)))
  chain = job.catch(() => undefined)
  await job.catch(() => undefined)
}

// What panel.ts calls from its engine hooks. Each is fail-open and returns a promise that never rejects.
// Hot-path events (prompt, tool, subagent) do not wait for the write; chain keeps the order.
async function recordStart($: EngineInterface, e: { cwd?: string }): Promise<void> {
  const model = await $.session.model().catch(() => undefined) // agent type: the engine does not expose it
  await record($, 'SessionStart', { cwd: e.cwd, model })
}
function recordPrompt($: EngineInterface): void { void record($, 'UserPromptSubmit', {}) }
function recordTool($: EngineInterface): void { void record($, 'PostToolUse', {}) }
function recordSpawn($: EngineInterface, subagentType: string, agentId: string): void {
  void record($, 'SubagentStart', { agent_type: subagentType, agent_id: agentId })
}
// A subagent's turn.complete is SubagentStop (keeps activity, does not wait); the main loop's is Stop/StopFailure.
function recordTurn($: EngineInterface, e: { agentId?: string; reason?: string }): Promise<void> {
  if (e.agentId) { void record($, 'SubagentStop', { agent_id: e.agentId }); return Promise.resolve() }
  return record($, e.reason === 'error' ? 'StopFailure' : 'Stop', {})
}
// The close write stays last in the chain (ordering kept), but session.end has 1.5s in all: when the chain
// is slow (a hung fs, a long queue) stop waiting after END_MS and let the job finish on its own, instead of
// being cut by the engine and replayed through failOpen.
async function recordEnd($: EngineInterface, e: { sessionId?: string }): Promise<void> {
  // Synchronously, before anything is queued: a hung fs call in the close job cannot leave the beat running,
  // and records still queued for this id are dropped as late (the close write follows them).
  if (e.sessionId) {
    closedHere.add(e.sessionId)
    if (e.sessionId === beatSession) { beat?.cancel(); beat = undefined; beatSession = '' }
  }
  let t: { cancel: () => void } | undefined
  const cap = new Promise<void>(resolve => { t = $.clock.after(END_MS, () => resolve()) })
  await Promise.race([record($, 'SessionEnd', { session_id: e.sessionId }), cap])
  t?.cancel()
}

// ponytail: a mod failure never blocks a tool (fail-open); the trap is a convenience, not security.
const failOpen = ($: EngineInterface, e: any, next: any) => next(e)

// hooks.json `modules` accepts one entry per plugin and a duplicate on(event) is refused,
// so panel.ts is the entry and chains the runtime-guard checks (ADR-005) ahead of its own.
// The loader refuses $ passed across an import: denySpawn gets `{}`, guardFile gets <home> as a string.
export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    const r = await next(e)
    if (e.source === 'startup') triageSessionStart() // card 440; dead session folders go at the first `guardar-pedido` of a new session
    await recordStart($, e)
    return r
  })

  on('turn.complete', async ($, e, next) => {
    const r = await next(e)
    await recordTurn($, e)
    return r
  })

  on('agent.spawn', ($, e, next) => denySpawn({}, e, async (x0: typeof e) => {
    const x = forceCuratorModel(x0) // verification of F3: a curator dispatch that does not ask for sonnet or above runs on sonnet
    // card 440: the decision is taken before the call, since an accepted reviewer pointer turns builderVisto off
    const closed = triageClosed(x.subagentType, x.prompt)
    const why = await triageSpawn(x.subagentType, x.prompt, () => triageIo($, x.cwd)).catch(err => closed ? triageError(err) : undefined)
    if (why) return { deny: why }
    const r = await next(x)
    if (r.agentId) { triageNote(x.subagentType); agentTypes.set(r.agentId, String(x.subagentType)); noteSpawn(x, r.agentId, r.model); recordSpawn($, x.subagentType, r.agentId) }
    return r
  })).catch(failOpen)

  on('prompt.submit', async ($, e, next) => {
    recordPrompt($)
    triageSubmit(e.text, e.origin?.kind, await $.clock.now()) // card 440
    // host limit, unproven: `prompt.submit` may not fire under `claude -p`; then no list exists and `--pedido-stdin` packs are accepted
    await triageSave(e.text, e.origin?.kind, () => triageIo($)).catch(err => console.error('dev-harness: triageSave failed:', err))
    return next(e)
  }).catch(failOpen)

  // BUG-001: every other tool call is activity too; recorded after the guards beneath have answered.
  // One matcher-less tool.call hook (the engine allows a single one): the tester lock first, then the activity record.
  on('tool.call', async ($, e: any, next) => {
    const denied = await testerDenied($, e, [e, e.input])
    if (denied) return { deny: denied }
    const r = await next(e)
    recordTool($)
    return r
  }).catch(failOpen)

  on('session.end', async ($, e, next) => {
    await Promise.all([recordEnd($, e), cleanSession($, e.sessionId).catch(() => undefined)])
    return next(e)
  }).catch(failOpen)

  on('tool.call', { tool: 'Edit' }, guardWrite).catch(failOpen)
  on('tool.call', { tool: 'Write' }, guardWrite).catch(failOpen)
  on('tool.call', { tool: 'NotebookEdit' }, async ($, e, next) => markDirty($, await next(e), e)).catch(failOpen)

  // R20: tell the session where its harness lives; a dh failure adds nothing (fail-open).
  on('prompt.compose', async ($, e, next) => {
    const r = await next(e)
    const section = await composeSection($).catch(() => undefined)
    const triage = await triageSection(async () => (await readProject($)).triage, () => sessionDirOf($)).catch(() => undefined)
    const more = [section, triage].filter(x => x !== undefined)
    return more.length ? { sections: [...r.sections, ...more] } : r
  }).catch(failOpen)

  // PRD-027 R3: the other tools that take a shell command get the gh guard only, on their command field.
  for (const tool of ['Monitor', 'PowerShell']) {
    on('tool.call', { tool } as any, async ($, e: any, next) => {
      const shell = denyCuratorShell(e) // verification of F3: the curator has no shell
      if (shell) return shell
      const ok = typeof e.command === 'string'
      // a PowerShell call without a readable command is denied for a kit subagent; a Monitor without one is not a shell command
      const denied = ok || tool === 'PowerShell' ? await guardGh($, ok ? e.command : '', e.agentId, !ok, tool === 'PowerShell').catch(() => undefined) : undefined
      return denied ? { deny: denied } : next(e)
    }).catch(failOpen)
  }

  // Issue #54: a remote clone or download asks the owner, for every agent type and the main session. The deny
  // above runs first at tool.call, so a command it refuses never gets here; an existing deny from the rules stays.
  for (const tool of ['Bash', 'Monitor', 'PowerShell']) {
    on('tool.check', { tool } as any, async ($, e: any, next) => {
      const r = await next(e)
      const cmd = e.input?.command
      const repo = r.decision === 'deny' || typeof cmd !== 'string' ? undefined : cloneAsk(cmd, tool === 'PowerShell')
      return repo !== undefined ? { ...r, decision: 'ask' as const, reason: ASK_MSG(repo) } : r
    }).catch(failOpen)
  }

  // SEC-042 S1/S2: the tester's playwright calls. The denies (a `filename`/`path` the MCP server would write outside
  // `tasks/<id>/evidence/`, absolute literal only; a scheme that is not http(s) or an unparsable `url`) live in `tool.call`, so they hold
  // even if `tool.check` never fires, and `tool.check` repeats them on the nested `input` (there an input key named `tool` or `agentId`
  // cannot hide the call); the two cover each other, and `tool.check` repeats the native `Write`/`Edit` lock too. Loopback http(s) follows the engine, another host asks (url and host in the
  // message). Other agents are untouched. Accepted limit (ADR-005): a redirect or a click inside the browser does not pass through here.
  on('tool.check', async ($, e: any, next) => {
    const r = await next(e)
    if (r.decision === 'deny' || !e.agentId || !isTesterType(agentTypes.get(e.agentId))) return r
    // Any error while judging a tester call is a constant deny (closed); other agents and the main session returned above.
    try {
      let denied = await testerDenied($, e, [e.input])
      // A native Write/Edit repeats the tool.call lock: an input key named `agentId` could hide it there (the engine's own `e.agentId` cannot be overwritten here).
      if (!denied && (e.tool === 'Write' || e.tool === 'Edit')) {
        const { user, cwd } = await homes($)
        denied = await testerWriteDenied(await harnessDir($, cwd), e.input?.file_path, cwd, user, p => $.fs.stat(p, { resolve: true }))
      }
      if (denied) return { ...r, decision: 'deny' as const, reason: denied }
      const v = navVerdict(e.tool, e.input)
      return v?.decision === 'ask' ? { ...r, decision: 'ask' as const, reason: v.reason } : r
    } catch {
      return { ...r, decision: 'deny' as const, reason: UNVERIFIED_MSG }
    }
  }).catch(failOpen)

  on('tool.call', { tool: 'Bash' }, async ($, e, next) => {
    const shell = denyCuratorShell(e) // verification of F3: the curator has no shell
    if (shell) return shell
    const denied = await guardBash($, e.command, e.agentId).catch(() => undefined)
    if (denied) return { deny: denied }
    const r = await next(e)
    if (r.deny === undefined && r.isError !== true && dirty.size) await clearGate($, e.command).catch(() => undefined)
    return r
  }).catch(failOpen)
}
