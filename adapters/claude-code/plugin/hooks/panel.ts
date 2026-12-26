import type { EngineInterface, Register } from 'claude-code'
import { forceCuratorModel, guardFile, homeFrom, noteSpawn, resolvePath, warnThenNext } from './runtime-guard.ts'
import { applyEvent, iso, limitsFrom, type Ev, type Limits, type Snap } from './snapshot-writer.ts'
import {
  dhArgv, type Harness, harnessArgv, HARNESS_SECTION, harnessText, mentionsAi, MSG, native, parseHarness,
} from './lib/gate.ts'
import { ASK_MSG, GH_ASK_MSG, cloneAsk, ghAsked } from './lib/gh-guard.ts'
import { isTesterType, navVerdict, outputPathDenied, skillVerdict, testerWriteDenied, UNVERIFIED_MSG } from './lib/tester-guard.ts'
import { composeTriageSection, detectVetoes, type Force, isOwnerPrompt, parseForce, readTriageSetting, type Veto } from './lib/triage.ts'
export { mentionsAi, harnessArgv, HARNESS_SECTION, harnessText, native, parseHarness, resolvePath }

// PRD-027 R4: agentId -> subagentType from agent.spawn; the gh/git push question and the tester lock read it.
const agentTypes = new Map<string, string>()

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
  return guardFile(home, e, (x: typeof e) => warnThenNext($, x, home, cwd, next), cwd, user)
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
// ponytail: readers between two composes reuse a none/failed answer, so no reader spawns dh per call.
// Resolved from the repository root, so a session opened in a subfolder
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

// Card 440: the last request of the owner, only for the triage hint of prompt.compose (module state; a mod reload resets it).
let request: { vetoes: Veto[]; force?: Force } = { vetoes: [] }

async function triageSection($: EngineInterface): Promise<{ id: string; text: string; scope: 'session' } | undefined> {
  try {
    if (readTriageSetting(await $.fs.read(`${await harnessDir($, await $.session.cwd())}/project.yaml`) as string) === 'off') return undefined
  } catch {} // no project.yaml = on
  const text = composeTriageSection(request.vetoes, request.force)
  return text ? { id: 'dh:triage', text, scope: 'session' } : undefined
}

// The AI-mention question is opt-in (`ai_mention_guard` in <home>/config.yaml); a dh that does not answer means no question.
async function aiGuardOn($: EngineInterface): Promise<boolean> {
  try {
    const argv = dhArgv($.plugin.root, ['config', '--json'])
    if (!argv) return false
    const r = await $.process.run(argv, { cwd: await $.session.cwd(), timeoutMs: 5_000 })
    return r.exitCode === 0 && JSON.parse(r.stdout).ai_mention_guard === 'on'
  } catch {
    return false
  }
}

// What a shell call (Bash, Monitor, PowerShell) has to ask the owner, or undefined. A PowerShell call without a readable
// command is asked for a kit subagent; a Monitor without one is not a shell command.
async function shellAsk($: EngineInterface, tool: string, e: any): Promise<string | undefined> {
  const cmd = e.input?.command
  const readable = typeof cmd === 'string'
  const ps = tool === 'PowerShell'
  const why: string[] = []
  const gh = readable || ps ? ghAsked(readable ? cmd : '', e.agentId, e.agentId ? agentTypes.get(e.agentId) : undefined, !readable, ps) : undefined
  if (gh) why.push(GH_ASK_MSG(gh.verb, gh.unknown))
  if (readable) {
    const repo = cloneAsk(cmd, ps) // issue #54: any agent and the main session
    if (repo !== undefined) why.push(ASK_MSG(repo))
    if (tool === 'Bash' && mentionsAi(cmd) && await aiGuardOn($)) why.push(MSG.ai)
  }
  return why.join('\n') || undefined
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
// The loader refuses $ passed across an import: guardFile gets <home> as a string.
export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    const r = await next(e)
    await recordStart($, e)
    return r
  })

  on('turn.complete', async ($, e, next) => {
    const r = await next(e)
    await recordTurn($, e)
    return r
  })

  on('agent.spawn', async ($, e, next) => {
    const x = forceCuratorModel(e) // verification of F3: a curator dispatch that does not ask for sonnet or above runs on sonnet
    const r = await next(x)
    if (r.agentId) { agentTypes.set(r.agentId, String(x.subagentType)); noteSpawn(x, r.agentId, r.model); recordSpawn($, x.subagentType, r.agentId) }
    return r
  }).catch(failOpen)

  on('prompt.submit', async ($, e, next) => {
    recordPrompt($)
    if (isOwnerPrompt(e.text, e.origin?.kind)) request = { vetoes: detectVetoes(e.text), force: parseForce(e.text) }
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
    await recordEnd($, e)
    return next(e)
  }).catch(failOpen)

  on('tool.call', { tool: 'Edit' }, guardWrite).catch(failOpen)
  on('tool.call', { tool: 'Write' }, guardWrite).catch(failOpen)

  // R20: tell the session where its harness lives; a dh failure adds nothing (fail-open).
  on('prompt.compose', async ($, e, next) => {
    const r = await next(e)
    const section = await composeSection($).catch(() => undefined)
    const triage = await triageSection($).catch(() => undefined)
    const more = [section, triage].filter(x => x !== undefined)
    return more.length ? { sections: [...r.sections, ...more] } : r
  }).catch(failOpen)

  // PRD-027 and issue #54: a shell command that writes remotely (kit or unknown subagent), downloads a remote repository or
  // mentions AI (opt-in) asks the owner. Never a deny, and a deny from the user's rules stays.
  for (const tool of ['Bash', 'Monitor', 'PowerShell']) {
    on('tool.check', { tool } as any, async ($, e: any, next) => {
      const r = await next(e)
      const why = r.decision === 'deny' ? undefined : await shellAsk($, tool, e)
      return why ? { ...r, decision: 'ask' as const, reason: why } : r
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

}
