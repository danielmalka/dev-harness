// PRD-027 2.3: a short rule on the command text, no parser. No I/O. Card 371 A1 (2026-12-05) adds the read pipeline below.
// ponytail: accepted false positives and bypasses are listed in PRD 2.3 and 2.4. Ceiling: any text that names
// `gh` or a git write word counts as a remote write unless it is a plain gh read or a plain grep; a kit subagent asks the owner for it.
import { mapQuoted, stripText, textScript } from './clone-text.ts'

// Word boundaries (PRD 2.3): a word starts at the start or after a char that is not a letter, digit or `_`.
const START = '(?<=^|[^A-Za-z0-9_])'
const word = (w: string, end = '(?=$|[^A-Za-z0-9_-])') => new RegExp(`${START}${w}${end}`)
const GH = word('gh', '(?=$|\\.exe|[^A-Za-z0-9_-])') // gh also ends before `.exe`, but not before `-` (gh-pages)
const GIT = word('git', '(?![A-Za-z0-9_])') // git ends before `-` too: git-push, git-lfs push
const WRITE = ['push', 'send-pack', 'subtree', 'p4', 'svn', 'dcommit', 'alias'].map(w => ({ w, re: word(w) }))

// gh reads (PRD 2.2): group -> allowed verbs.
const READ: Record<string, string[]> = {
  pr: ['view', 'diff', 'list', 'status', 'checks'], issue: ['view', 'list', 'status'], repo: ['view', 'list'],
  run: ['view', 'list', 'watch'], release: ['view', 'list'], workflow: ['view', 'list'],
}
const SAFE_CH = /[A-Za-z0-9._/:=,@%+?-]/ // outside quotes; `?` for a query string; `&`, `;`, `|`, `$`, `\`, `<`, `>`, `(`, `)` stay out
const API_FLAG = /^(--paginate|-i|--include|--silent)$/ // flags without a value
const API_VALUE = /^(--jq|-q|--cache)$/ // flags with a value, consumed with the next token
const API_EQ = /^(--jq|--cache)=/
const JQ = /^(--jq|-q)$/
const HEADER = /^(-H|--header)$/
const ACCEPT = /^accept: ?[\w.+/-]+$/i // the only header a read may set
const isR = (x: string | undefined) => x === '-R' || x === '--repo'
// Card 371 A1: a quoted `gh api` endpoint is a path (has `/`), never a flag, a full URL or graphql.
const ENDPOINT = /^[A-Za-z0-9._/:=,@%+?&-]+$/
const isQuotedEndpoint = (x: string) => ENDPOINT.test(x) && x.includes('/') && !x.startsWith('-') && !x.includes('://')
// How many `gh api` arguments are not a flag nor a flag value: a quoted endpoint must be the only one.
function apiPositionals(rest: string[]): number {
  let n = 0
  for (let j = 0; j < rest.length; j++) {
    if (API_VALUE.test(rest[j]!) || HEADER.test(rest[j]!) || rest[j] === '-X' || rest[j] === '--method') j++
    else if (!rest[j]!.startsWith('-')) n++
  }
  return n
}

// `>/dev/null` or `2>/dev/null` as a whole word only discards output; every other redirection stays out.
const DEV_NULL = /2?>\/dev\/null(?= |$)/y
// `--web` / `-w`, alone or in a cluster, opens a browser.
const WEB = /^(--web|-[A-Za-z]*w)/
const SEARCH_KIND = /^(code|commits|issues|prs|repos)$/

// Shell-aware split: a space outside quotes ends a token; quotes are dropped and mark the token as quoted. Single quotes
// are literal up to the next `'`; a double-quoted text must hold no `$`, backtick or backslash. Any other char outside
// quotes, or a quote left open, is not a read (undefined).
function tokenize(raw: string): { t: string[]; q: boolean[] } | undefined {
  const t: string[] = [], q: boolean[] = []
  let cur = '', isQ = false, inTok = false, quote = ''
  const flush = () => { if (inTok) { t.push(cur); q.push(isQ) } cur = ''; isQ = false; inTok = false }
  const s = raw.replace(/^[ \t]+/, '').replace(/(?<![ \t])[ \t]+$/, '') // only what the shell trims, never U+00A0
  for (let i = 0; i < s.length; i++) {
    const c = s[i]!
    if (quote) {
      if (c === quote) quote = ''
      else if (quote === '"' && /[$`\\]/.test(c)) return undefined
      else cur += c
    } else if (c === ' ') flush()
    else if (!inTok && (DEV_NULL.lastIndex = i, DEV_NULL.test(s))) i = DEV_NULL.lastIndex - 1
    else if (c === "'" || c === '"') { quote = c; isQ = inTok = true }
    else if (SAFE_CH.test(c)) { cur += c; inTok = true }
    else return undefined
  }
  if (quote) return undefined
  flush()
  return { t, q }
}

// Left to right (PRD 2.2): a value flag consumes the next token whatever it looks like; a value flag without one is not a read.
// A quoted token passes only as the value of --jq / -q, or (api) of -H / --header when it is an Accept header.
function isGhRead(raw: string): boolean {
  const tk = tokenize(raw)
  if (!tk) return false
  const { t, q } = tk
  if (!/(^|\/)gh(\.exe)?$/.test(t[0] ?? '') || q[0]) return false
  let i = 1
  while (isR(t[i])) { if (i + 1 >= t.length || q[i] || q[i + 1]) return false; i += 2 }
  const group = t[i]
  if (q[i] || t.some((x, k) => !q[k] && x.includes('?') && (group !== 'api' || !/^[^?-][^?]*\/[^?]*\?/.test(x)))) return false // `?` only in a `gh api` endpoint, never a bare glob
  if (!group || group === '--version' || group === 'status') return !q.some(Boolean)
  // A search term may be quoted; the kind may not, and no token, quoted or not, may open the browser.
  if (group === 'search') return SEARCH_KIND.test(t[i + 1] ?? '') && !q[i + 1] && !t.slice(i + 2).some(x => WEB.test(x))
  const rest = t.slice(i + 1), rq = q.slice(i + 1)
  if (group === 'api' || group === 'auth') {
    const api = group === 'api'
    // strict: only the flags of the table; -R / --repo is not one of them
    if (api ? rest.some((x, k) => !rq[k] && (x.includes('://') || x === 'graphql')) : rest[0] !== 'status' || rq.some(Boolean)) return false // a full URL can send the token away
    for (let j = api ? 0 : 1; j < rest.length; j++) {
      const x = rest[j]!
      if (api && HEADER.test(x)) { j++; if (!rq[j] || !ACCEPT.test(rest[j] ?? '')) return false; continue }
      if (api && x.startsWith('--header=')) { if (!rq[j] || !ACCEPT.test(x.slice(9))) return false; continue }
      if ((api ? API_VALUE : /^(-h|--hostname)$/).test(x)) { j++; if (j >= rest.length || (rq[j] && !JQ.test(x))) return false; continue }
      if (api && (x === '-X' || x === '--method')) { if (rest[++j] !== 'GET') return false; continue } // card 371 A1: GET only
      if (api && (x === '-XGET' || x === '--method=GET')) continue
      if (api && rq[j] && isQuotedEndpoint(x) && apiPositionals(rest) === 1) continue
      if (rq[j] && !(api && x.startsWith('--jq='))) return false
      if (!x.startsWith('-')) continue
      if (api ? !API_FLAG.test(x) && !API_EQ.test(x) : !/^(-a|--active|(-h|--hostname)=.*)$/.test(x)) return false
    }
    return true
  }
  const a: string[] = []
  for (let j = 0; j < rest.length; j++) {
    const x = rest[j]!
    if (isR(x)) { j++; if (j >= rest.length || rq[j] || rq[j - 1]) return false }
    else if (JQ.test(x)) { if (++j >= rest.length) return false } // the jq program may be quoted
    else if (rq[j] && !x.startsWith('--jq=')) return false
    else a.push(x)
  }
  return Object.hasOwn(READ, group) && (!a[0] || READ[group]!.includes(a[0])) // `toString` is no group
}

// Card 371 A1 (owner, 2026-12-05): a read may start with `cd <dir> &&` and pipe into filters that only read stdin.
// Only space or tab around `cd` (a newline there ran a hidden first command, review of 665a472), and one word as <dir>.
const CD = /^[ \t]*cd[ \t]+[A-Za-z0-9._/~-]+[ \t]*&&[ \t]*/
// Each filter reads stdin only: no long option (`sort --compress-program` runs a program), no option that writes or
// reads a file (`sort -o`, `-T`; `grep -f`, `-r`; `jq -f`, `-L`), and no file argument. grep and jq keep one positional,
// the pattern or the filter (none for grep after `-e`). `values`: short options that take a value.
type FilterSpec = { values: string; banned: string; maxPos: number }
const FILTERS: Record<string, FilterSpec> = {
  head: { values: 'nc', banned: '', maxPos: 0 }, tail: { values: 'nc', banned: '', maxPos: 0 }, wc: { values: '', banned: '', maxPos: 0 },
  sort: { values: 'ktS', banned: 'oT', maxPos: 0 }, uniq: { values: 'fsw', banned: '', maxPos: 0 },
  cut: { values: 'dfcb', banned: '', maxPos: 0 }, grep: { values: 'emABC', banned: 'frRd', maxPos: 1 },
  jq: { values: '', banned: 'fL', maxPos: 1 },
}

// The line as `;` / `&&` parts, each split into its `|` segments, outside quotes; undefined on an open quote or an
// empty segment (`||`, `;;`, a trailing `;`). A lone `&` stays in its segment, where tokenize rejects it.
function lineParts(raw: string): string[][] | undefined {
  let part: string[] = [], cur = '', quote = ''
  const parts = [part]
  for (let i = 0; i < raw.length; i++) {
    const c = raw[i]!
    if (quote) { if (c === quote) quote = ''; cur += c }
    else if (c === "'" || c === '"') { quote = c; cur += c }
    else if (c === '|') { part.push(cur); cur = '' }
    else if (c === ';' || (c === '&' && raw[i + 1] === '&')) {
      part.push(cur); cur = ''
      parts.push(part = [])
      if (c === '&') i++
    } else cur += c
  }
  part.push(cur)
  return quote || parts.some(p => p.some(x => !x.trim())) ? undefined : parts
}

function isReadFilter(seg: string): boolean {
  const tk = tokenize(seg)
  if (tk && !tk.q[0] && tk.t[0] === 'base64') return tk.t.length === 2 && /^(-d|-D|--decode)$/.test(tk.t[1]!) // decode stdin only
  const spec = tk && !tk.q[0] && Object.hasOwn(FILTERS, tk.t[0] ?? '') ? FILTERS[tk.t[0]!] : undefined
  if (!tk || !spec) return false
  let pos = 0, usedE = false
  for (let j = 1; j < tk.t.length; j++) {
    const x = tk.t[j]!
    if (x.startsWith('--')) return false
    if (x === '-' || !x.startsWith('-')) { pos++; continue }
    for (let k = 1; k < x.length; k++) {
      const c = x[k]!
      if (spec.banned.includes(c)) return false
      if (!spec.values.includes(c)) continue
      if (c === 'e') usedE = true
      if (k === x.length - 1 && ++j >= tk.t.length) return false // the value is the next token
      break // the rest of the cluster, or the next token, is the value
    }
  }
  return pos <= (usedE ? 0 : spec.maxPos)
}

const isEcho = (part: string[]) => {
  const tk = part.length === 1 ? tokenize(part[0]!) : undefined
  return !!tk && !tk.q[0] && tk.t[0] === 'echo' && !hit(part[0]!.toLowerCase()) // a quoted write still asks
}

// Gh reads, optionally after `cd <dir> &&`, joined by `;` or `&&` (plain `echo` allowed between them) and piped into
// read filters. Only gh, echo and the filters run, so a `git` word in them is text (`gh pr view 1 | grep 'git push'`).
function isReadPipeline(raw: string): boolean {
  let read = false
  const parts = lineParts(raw.replace(CD, ''))
  const ok = !!parts && parts.every(p => isEcho(p) || (isGhRead(p[0]!) && p.slice(1).every(isReadFilter) && (read = true)))
  return ok && read
}

// Issue #54: the repository a remote clone or download names, or undefined. The caller asks the owner (never denies).
// Word-based and fail-safe: `git` plus clone / fetch / pull / submodule anywhere, and any token that looks remote
// (a URL, `user@host:path`, or `host:path` with a host of 2+ chars, so `c:/x` is local). No subcommand parsing.
// shortcut: `git fetch origin main:main` and `git clone ./local host:d` ask too; the ask is a prompt, never a deny.
// Unanchored, so a remote inside a token (`{git@h:o/r,}`, `url=git@h:o/r`) is found; the match is the repository part.
const REMOTE = /(?<![^\s{,=])[^\s{,=]*:\/\/[^\s,}]*|(?<![\w.-])[\w.-]+@[\w.-]+:[^\s,}]*|(?<![\w.-])[\w.-]{2,}:(?!\/\/)[^\s,}]+/
const FETCHY = word('(?:clone|fetch|pull|submodule|remote|archive|autocorrect)') // autocorrect: `-c help.autocorrect=1 clon` hides the verb
const repoOf = (a: string) => (a.replace(/[;&|)<>]+$/, '').replace(/^[\w.-]{2,}:(?!\/\/)/, '').replace(/^.*?(:\/\/[^/]*\/|@[^:]*:)/, '').replace(/\.git$|\/$/g, '').split('/').slice(-2).join('/')) || 'um repositório remoto' // never empty: the caller asks on `!== undefined`
// A download inside a string that a shell or evaluator runs (`bash -c '...'`, `eval`, `ssh h '...'`, `su -c`) is read without quotes.
const SHELL_STRING = /(?<![\w.-])(?:eval|ssh|su|bash|sh|zsh|dash|ksh|fish)(?![\w.-])/
export function cloneAsk(command: string, powershell = false): string | undefined {
  // FIX-204: a text-only script is left out; the rest answers alone, and the whole command only if it may run the body's work.
  const script = powershell ? undefined : textScript(command)
  if (!script) return askOne(command, powershell)
  return askOne(script.rest, false) ?? (script.inert ? undefined : askOne(command, false))
}
function askOne(command: string, powershell: boolean): string | undefined {
  if (!powershell) command = stripText(command)
  if (!powershell && /^\s*(grep|egrep|fgrep)\s/.test(command) && !/[;|&$()<>`\n]/.test(command)) return undefined
  const cont = powershell ? /`\r?\n/g : /\\\r?\n/g
  // A continuation is a space or nothing (`cl\<LF>one`): try both. Bash: backslashes removed, and as `/`; PowerShell: backtick removed, backslash as `/`.
  // Quotes are dropped two ways: plain (a quoted verb or endpoint is seen), and with `;|&` and newlines inside the quotes
  // blanked (a quoted `--jq '. | .'` must not cut the command before the endpoint).
  const unq = [(s: string) => s.replace(/['"]/g, ''), (s: string) => mapQuoted(s.replace(/\\[;|&]/g, ' '), m => m.slice(1, -1).replace(/[;|&\r\n]/g, ' '))]
  for (const t of [' ', ''].flatMap(sub => unq.flatMap(f => { const lc = f(command.toLowerCase().replace(cont, sub)); return powershell ? [lc.replace(/`/g, '').replace(/\\/g, '/')] : [lc.replace(/\\/g, ''), lc.replace(/\\/g, '/')] }))) {
    const r = GIT.test(t) && FETCHY.test(t) && REMOTE.exec(t)
    if (r) return repoOf(r[0])
    // Linear overall: the segment end is found once per segment, only the first 3 plain tokens are read per match,
    // and the tarball scan runs once per segment (a later gh in the same segment sees a suffix of the same tokens).
    // forkClone: `-c` / `--clone` is read once per segment, like noDl (card 371: a repeated `gh repo fork` was quadratic).
    let segEnd = -1, noDl = false, forkClone: boolean | undefined
    for (const m of t.matchAll(new RegExp(GH.source, 'g'))) {
      let from = m.index! + 2
      if (t.startsWith('.exe', from)) from += 4
      if (m.index! >= segEnd) { const k = t.slice(from).search(/[;|&\n]/); segEnd = k < 0 ? t.length : from + k; noDl = false; forkClone = undefined }
      const seg = t.slice(from, segEnd)
      const plain: string[] = []
      for (const x of seg.matchAll(/\S+/g)) { if (!x[0].startsWith('-')) plain.push(x[0]); if (plain.length === 3) break }
      if (plain[0] === 'repo' && plain[1] === 'clone') return repoOf(plain[2] ?? 'o repositório atual')
      if (plain[0] === 'repo' && plain[1] === 'fork' && (forkClone ??= seg.split(/\s+/).some(x => x === '-c' || x.startsWith('--clone')))) return repoOf(plain[2] ?? 'o repositório atual')
      if (plain[0] === 'api' && !noDl) {
        let dl: string | undefined
        for (const x of seg.matchAll(/\S+/g)) if (!x[0].startsWith('-') && /tarball|zipball/.test(x[0])) { dl = x[0]; break }
        if (dl) return /repos\/([^/]+\/[^/]+)/.exec(dl)?.[1] ?? repoOf(dl)
        noDl = true
      }
    }
  }
  const runtime = runtimeDownload(command, powershell) ?? (!powershell && SHELL_STRING.test(command) ? runtimeDownload(command.replace(/['"]/g, ''), powershell) : undefined) // also what a `sh -c '...'` string holds
  if (runtime !== undefined) return runtime
  // Backstop for escaped separators / quote tricks that cut the command before the endpoint: on the raw text,
  // the gh executable, then `api`, then tarball|zipball anywhere. A false positive is only an extra prompt.
  const raw = command.toLowerCase()
  // Linear scan (one lazy regex backtracks cubically): first gh word, then first api word after it, then indexOf.
  const endOf = (re: RegExp, from: number) => { re.lastIndex = from; const m = re.exec(raw); return m ? m.index + m[0].length : -1 }
  const g = endOf(/(?<![\w.-])gh(?:\.exe)?(?![\w.-])/g, 0)
  const a = g < 0 ? -1 : endOf(/(?<![\w.-])api(?![\w.-])/g, g)
  if (a >= 0 && (raw.indexOf('tarball', a) >= 0 || raw.indexOf('zipball', a) >= 0)) {
    return /repos\/([^/\s"'\\]+\/[^/\s"'\\]+)\/(?:tarball|zipball)/.exec(raw)?.[1] ?? 'repositório remoto'
  }
  return undefined
}

// Card 371 (risk accepted in card 368, resolved in 0.63.0): a download whose endpoint is built at run time
// (`gh api repos/o/r/$T`, `tar$'ball'`, `gh api "$E"`, `gh api $(cat e)`) or a `gh release download --archive` asks.
// Kit subagents are already asked about these forms (ghAsked); this adds a prompt for the main session and non-kit agents.
// One pass: quoted spaces and separators are masked, the command is cut into segments, each token is read once.
const RUNTIME_LABEL = 'repositório remoto (endpoint montado em tempo de execução)'
const API_VALUE_FLAGS = /^(--jq|-q|--cache|-h|--header|-x|--method|-f|--field|--raw-field|--input|-t|--template|-p|--preview|--hostname)$/
function runtimeDownload(command: string, powershell: boolean): string | undefined {
  const lc = mapQuoted(command.toLowerCase().replace(powershell ? /`\r?\n/g : /\\\r?\n/g, ' '), m => m.replace(/[\s;|&]/g, '\u0001'))
  const dynamic = powershell ? /\$/ : /[$`]/
  for (const seg of lc.split(/[;|&\n]/)) {
    const t = seg.trim().split(/\s+/)
    const g = t.findIndex(x => /(^|[/\\])gh(\.exe)?$/.test(x.replace(/['"]/g, '')))
    if (g < 0) continue
    const plain: string[] = []
    for (let j = g + 1; j < t.length; j++) {
      const x = t[j]!
      if (x === '-r' || x === '--repo') { j++; continue }
      if (plain[0] === 'api' && API_VALUE_FLAGS.test(x)) { j++; continue }
      if (x.startsWith('-')) continue
      plain.push(x)
      if (plain[0] === 'api' && plain.length === 2) { if (dynamic.test(x)) return RUNTIME_LABEL; break }
      if (plain.length === 2) break
    }
    // `-A` matched as a prefix: pflag takes a value glued to the short option (`-Azip`, `-A=zip`; tokens are lowercased here)
    if (plain[0] === 'release' && plain[1] === 'download' && t.some(x => /^-a/.test(x) || x === '--archive' || x.startsWith('--archive='))) {
      const r = t.findIndex(x => x === '-r' || x === '--repo'), eq = t.find(x => x.startsWith('--repo='))
      const repo = eq?.slice(7) ?? (r >= 0 ? t[r + 1] : undefined)
      return repo ? repoOf(repo.replace(/[\u0001'"]/g, '')) : 'o repositório atual'
    }
  }
  return undefined
}

// The kit is pt-BR only (ADR-011): one message, no language pair.
export const ASK_MSG = (repo: string) => `dev-harness: este comando baixa o repositório remoto \`${repo}\`. Confirme com o dono antes de rodar.`

// The name for the question: `gh pr merge`, `git push`, or just `gh` / `git`.
function verbOf(text: string, ghHit: boolean): string {
  if (!ghHit) return `git ${WRITE.find(x => x.re.test(text))?.w ?? ''}`.trim()
  const words = text.slice(text.search(GH) + 2).split(/\s+/).filter(x => /^[a-z][\w-]*$/.test(x))
  return ['gh', ...(words[0] === 'api' ? ['api'] : words.slice(0, 2))].join(' ')
}

const hit = (t: string) => GIT.test(t) && WRITE.some(x => x.re.test(t))

// The matched verb ('gh pr merge', 'git push', 'gh'), or undefined when the command is not a remote write.
// `powershell`: the backtick is an ignored escape there, so it is removed and no exception applies (PRD 2.3).
export function ghWriteVerb(command: string, powershell = false): string | undefined {
  const lc = command.toLowerCase()
  const cur = lc.replace(powershell ? /\\/g : /\\\\/g, '/').replace(powershell ? /['"`]/g : /[\\'"]/g, '')
  // Bash: also the text with every backslash removed, since a backtick substitution drops one backslash layer first.
  const texts = powershell ? [cur] : [lc.replace(/[\\'"]/g, ''), cur]
  const gitHit = texts.some(hit)
  const text = texts.find(t => (gitHit ? hit(t) : GH.test(t)))
  if (text === undefined) return undefined
  const ghHit = GH.test(text)
  if (powershell) return verbOf(text, ghHit)
  // A newline or carriage return could hide a second command; a `git` write word outside quotes is never exempt.
  if (!/[\r\n]/.test(command) && !hit(lc.replace(/'[^']*'|"[^"]*"/g, ' ')) && isReadPipeline(command)) return undefined
  if (/^\s*(grep|egrep|fgrep)\s/.test(command) && !/[;|&$()<>`\n]/.test(command)) return undefined
  return verbOf(text, ghHit)
}

// PRD-027, since 2.4.5 a question and never a deny. `unknown` = the agentId has no recorded type.
export const GH_ASK_MSG = (verb: string, unknown: boolean) => `dev-harness: \`${verb}\` é uma escrita remota pedida por um subagente${unknown ? ' de tipo desconhecido (unknown subagent type)' : ' do kit'}. Confirme com o dono antes de rodar.`

// Whether a shell call asks the owner. Kit subagents (dh:) and unknown ids are
// asked on a match; the main session (no agentId) and non-kit subagents are not.
export function ghAsked(command: string, agentId: unknown, type: string | undefined, unreadable = false, powershell = false): { verb: string; unknown: boolean } | undefined {
  if (!agentId) return undefined
  if (type !== undefined && !type.startsWith('dh:')) return undefined
  const verb = unreadable ? 'comando ilegível' : ghWriteVerb(command, powershell)
  return verb ? { verb, unknown: type === undefined } : undefined
}
