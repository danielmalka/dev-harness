// SEC-042 S1/S2: the two runtime locks of the `tester` subagent (a web page can carry a prompt injection).
// Pure decisions only; the caller owns `$` and passes what it needs as arguments. Fail open stays with the caller (ADR-005).
import { resolvePath } from '../runtime-guard.ts'

// The agent type the engine saw at spawn: the kit's qualified name or the bare one.
export const isTesterType = (type: unknown): boolean => typeof type === 'string' && ['dh:tester', 'tester'].includes(type.toLowerCase())

export type Stat = (path: string) => Promise<{ realPath?: string } | undefined>

// Where `abs` (absolute, `..` not folded: the file system folds it after following links) really lands: the real path of
// the nearest existing ancestor plus the tail that does not exist yet. A `.`/`..` in that tail, a UNC path or a withheld
// real path is undefined (unplaceable, the caller denies).
async function place(stat: Stat, abs: string): Promise<string | undefined> {
  if (/^[\\/]{2}/.test(abs) || !/^(\/|[A-Za-z]:[\\/])/.test(abs)) return undefined
  const lead = abs.startsWith('/') ? '/' : ''
  const parts = abs.split(lead ? '/' : /[\\/]+/).filter(Boolean) // POSIX: `\` is an ordinary character, not a separator
  const tail: string[] = []
  for (let n = parts.length; n >= (lead ? 0 : 1); n--) {
    const own = lead + parts.slice(0, n).join('/') + (!lead && n === 1 ? '/' : '') // `C:` alone is drive-relative: ask for `C:/`
    const st = await (async () => stat(own))().catch(() => undefined)
    if (st?.realPath) {
      if (tail.some(s => s === '.' || s === '..')) return undefined
      // resolvePath folds `\` into `/`: only a drive path may go through it
      return lead ? `/${[...st.realPath.split('/'), ...tail].filter(Boolean).join('/')}` : resolvePath('/', [st.realPath, ...tail].join('/'))
    }
    if (n > 0) tail.unshift(parts[n - 1]!)
  }
  return undefined
}

// Control characters and backticks are escaped: the path is untrusted text inside a code span.
const esc = (s: string) => s.replace(/[\u0000-\u001f\u007f-\u009f\u2028\u2029]/g, c => `\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`).replace(/`/g, '\\u0060')
// A value that is not text is never converted (`String()` on `{toString: null}` throws): a constant stands in.
export const WRITE_MSG = (file: unknown) => `dev-harness: o tester escreve só em \`tasks/<id>/evidence/\` do harness dir (trava de runtime do dev-harness); \`${typeof file === 'string' ? esc(file) : 'valor que não é texto'}\` fica fora. Devolva ao Coordinator o que precisar de outro arquivo.`

// S1: the deny message, or undefined when `filePath` really lands in `<root>/tasks/<one segment>/evidence/<something>`.
// `root` is the harness dir. Both ends are resolved with `stat` (links followed) and compared by path segments, never by text prefix.
export async function testerWriteDenied(root: string, filePath: unknown, cwd: string, userHome: string, stat: Stat): Promise<string | undefined> {
  if (typeof filePath !== 'string' || !filePath) return WRITE_MSG(filePath)
  const expanded = userHome ? filePath.replace(/^~(?=$|[\\/])/, userHome) : filePath
  const abs = /^(\/|[A-Za-z]:[\\/]|[\\/]{2})/.test(expanded) ? expanded : `${cwd.replace(/[\\/]+$/, '')}/${expanded}`
  const [real, base] = await Promise.all([place(stat, abs), place(stat, root)])
  if (real === undefined || base === undefined) return WRITE_MSG(filePath)
  const f = real.split('/').filter(Boolean), r = base.split('/').filter(Boolean), n = r.length
  const inside = f.length > n + 3 && r.every((s, i) => f[i] === s) && f[n] === 'tasks' && f[n + 2] === 'evidence'
  return inside ? undefined : WRITE_MSG(filePath)
}

// S1 for the MCP server: a `mcp__playwright__*` call whose input carries `filename` or `path` makes the server write that file itself
// (screenshot, snapshot, console log), past the `Write` lock. Same rule as `Write`, but only a LITERAL absolute path counts (`/...` or a
// drive `X:\` / `X:/`): the server resolves a relative one against its own cwd, which the hook does not know, and expands no `~`.
// The deny message, or undefined when not ours or inside `evidence/`.
export async function outputPathDenied(tool: unknown, input: unknown, root: string, stat: Stat): Promise<string | undefined> {
  if (typeof tool !== 'string' || !tool.startsWith('mcp__playwright__') || typeof input !== 'object' || input === null) return undefined
  for (const key of ['filename', 'path']) {
    const v = (input as any)[key]
    if (v === undefined) continue
    if (typeof v !== 'string' || !/^(\/|[A-Za-z]:[\\/])/.test(v)) return WRITE_MSG(v)
    const out = await testerWriteDenied(root, v, '/', '', stat)
    if (out) return out
  }
  return undefined
}

// Loopback as the URL parser spells it: `localhost`, 127.0.0.0/8 (the parser folds `127.1`, `0x7f.1` and `2130706433` into dotted form) and `[::1]`.
// `0.0.0.0`, `localhost.evil.com`, `127.0.0.1.evil.com` and a name that merely resolves to loopback are not (P5: asking is the safe side).
const LOOPBACK_V4 = /^127\.(?:\d{1,3})\.(?:\d{1,3})\.(?:\d{1,3})$/
const isLoopback = (host: string) => host === 'localhost' || host === '[::1]' || LOOPBACK_V4.test(host)

export type NavVerdict = { decision: 'ask' | 'deny'; reason: string } | undefined

const SHOWN = 200 // the url in the question is cut here: a query can carry the data that leaves
// `url` is the parser's `href` (no raw spaces or newlines); control characters and backticks are escaped anyway, and a cut says how much was left out.
export const ASK_NAV = (host: string, url: string) => `dev-harness: o tester vai navegar para o host externo \`${esc(host)}\`, URL \`${esc(url.slice(0, SHOWN))}${url.length > SHOWN ? `… (+${url.length - SHOWN} caracteres)` : ''}\`. Confirme com o dono antes de abrir.`
// The tester's call could not be judged (an error in the lock): closed, because it may only write under `evidence/`.
export const UNVERIFIED_MSG = 'dev-harness: o tester só escreve em `tasks/<id>/evidence/` (trava de runtime do dev-harness); a chamada não pôde ser verificada e foi negada.'
export const DENY_NAV = (what: string) => `dev-harness: o tester só abre http(s) (trava de runtime do dev-harness); ${what} foi negado.`

// S2: the verdict for the `url` of one playwright MCP call. undefined = not ours (no `url`, or loopback http(s)).
export function urlVerdict(url: unknown): NavVerdict {
  let u: URL
  try {
    if (typeof url !== 'string') throw new Error('not a string')
    u = new URL(url)
  } catch {
    return { decision: 'deny', reason: DENY_NAV('uma URL que não dá para analisar') }
  }
  if (u.protocol !== 'http:' && u.protocol !== 'https:') return { decision: 'deny', reason: DENY_NAV(`o esquema \`${u.protocol}\``) }
  return isLoopback(u.hostname) ? undefined : { decision: 'ask', reason: ASK_NAV(u.hostname, u.href) }
}

// The tool call of the tester: any `mcp__playwright__*` whose input carries a `url` (`browser_navigate`, `browser_tabs` with `action: new`).
export function navVerdict(tool: unknown, input: unknown): NavVerdict {
  if (typeof tool !== 'string' || !tool.startsWith('mcp__playwright__')) return undefined
  if (typeof input !== 'object' || input === null || !('url' in input) || (input as any).url === undefined) return undefined
  return urlVerdict((input as any).url)
}

// A skill with `context: fork` could open a subagent of another type outside this lock: the tester loads only `ui-verification`.
export const SKILL_MSG = 'dev-harness: o tester só carrega a skill `ui-verification` (trava de runtime do dev-harness); outra skill foi negada.'
// The deny message for one `Skill` call, or undefined when not ours or it is `ui-verification`. The field is `skill` (`name` too, no guess); anything else is denied.
export function skillVerdict(tool: unknown, input: unknown): string | undefined {
  if (tool !== 'Skill') return undefined
  const o = typeof input === 'object' && input !== null ? (input as any) : {}
  const names = [o.skill, o.name].filter(v => v !== undefined)
  return names.length > 0 && names.every(v => v === 'ui-verification' || v === 'dh:ui-verification') ? undefined : SKILL_MSG
}
