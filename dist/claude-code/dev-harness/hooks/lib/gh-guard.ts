// PRD-027 2.3: a short rule on the command text, no parser. No I/O. Card 371 A1 (2026-12-05) adds the read pipeline below.
// ponytail: accepted false positives and bypasses are listed in PRD 2.3 and 2.4. Ceiling: any text that names
// `gh` or a git write word is denied unless it is a plain gh read or a plain grep; the main session runs the rest.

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

// Shell-aware split: a space outside quotes ends a token; quotes are dropped and mark the token as quoted. Single quotes
// are literal up to the next `'`; a double-quoted text must hold no `$`, backtick or backslash. Any other char outside
// quotes, or a quote left open, is not a read (undefined).
function tokenize(raw: string): { t: string[]; q: boolean[] } | undefined {
  const t: string[] = [], q: boolean[] = []
  let cur = '', isQ = false, inTok = false, quote = ''
  const flush = () => { if (inTok) { t.push(cur); q.push(isQ) } cur = ''; isQ = false; inTok = false }
  for (const c of raw.trim()) {
    if (quote) {
      if (c === quote) quote = ''
      else if (quote === '"' && /[$`\\]/.test(c)) return undefined
      else cur += c
    } else if (c === ' ') flush()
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
  if (!group || group === '--version' || group === 'status' || group === 'search') return !q.some(Boolean)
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
  return !!READ[group] && (!a[0] || READ[group]!.includes(a[0]))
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

// The `|` segments outside quotes; undefined on an open quote or an empty segment (`||`).
function pipeSegments(raw: string): string[] | undefined {
  const segs: string[] = []
  let cur = '', quote = ''
  for (const c of raw) {
    if (quote) { if (c === quote) quote = ''; cur += c }
    else if (c === "'" || c === '"') { quote = c; cur += c }
    else if (c === '|') { segs.push(cur); cur = '' }
    else cur += c
  }
  segs.push(cur)
  return quote || segs.some(x => !x.trim()) ? undefined : segs
}

function isReadFilter(seg: string): boolean {
  const tk = tokenize(seg)
  const spec = tk && !tk.q[0] ? FILTERS[tk.t[0] ?? ''] : undefined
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

// A gh read, optionally after `cd <dir> &&` and piped into read filters. Only gh and the filters run, so a `git`
// word in it is text (`gh pr view 1 | grep 'git push'`).
function isReadPipeline(raw: string): boolean {
  const segs = pipeSegments(raw.replace(CD, ''))
  return !!segs && isGhRead(segs[0]!) && segs.slice(1).every(isReadFilter)
}

// Issue #54: the repository a remote clone or download names, or undefined. The caller asks the owner (never denies).
// Word-based and fail-safe: `git` plus clone / fetch / pull / submodule anywhere, and any token that looks remote
// (a URL, `user@host:path`, or `host:path` with a host of 2+ chars, so `c:/x` is local). No subcommand parsing.
// shortcut: `git fetch origin main:main` and `git clone ./local host:d` ask too; the ask is a prompt, never a deny.
// Unanchored, so a remote inside a token (`{git@h:o/r,}`, `url=git@h:o/r`) is found; the match is the repository part.
const REMOTE = /(?<![^\s{,=])[^\s{,=]*:\/\/[^\s,}]*|(?<![\w.-])[\w.-]+@[\w.-]+:[^\s,}]*|(?<![\w.-])[\w.-]{2,}:(?!\/\/)[^\s,}]+/
const FETCHY = word('(?:clone|fetch|pull|submodule|remote|archive|autocorrect)') // autocorrect: `-c help.autocorrect=1 clon` hides the verb
const repoOf = (a: string) => (a.replace(/[;&|)<>]+$/, '').replace(/^[\w.-]{2,}:(?!\/\/)/, '').replace(/^.*?(:\/\/[^/]*\/|@[^:]*:)/, '').replace(/\.git$|\/$/g, '').split('/').slice(-2).join('/')) || 'um repositório remoto' // never empty: the caller asks on `!== undefined`
// Text is not a download: a heredoc body and the quoted arguments of commands that only print or store text are
// dropped before the net runs. Fail-safe: anything not clearly inert (an unknown receiver, a `$(` or backtick, a
// backslash, an open quote, a pipe into a command that could run the text) keeps the text analyzed. Bash only.
// shortcut: text written to a file in one command and run by ANOTHER command (`cat > x.sh <<'EOF'`, later `bash x.sh`) is
// not seen; a runner or a path command in the same command turns the removal off, and a clone inside the later command still asks.
// Commands whose stdin is data, never code. `git` and `gh` are not here as plain receivers: an alias or an extension
// runs the body (`git -c alias.y='!bash' y`), so only the exact text subcommands count (`git commit|tag`, `gh pr|issue
// create|edit|comment`). `git -c` (a config alias) fails the match, and so does anything but `-C <dir>` before the subcommand.
// A plain `NAME=value` before the command is fine, unless the name or the value can change which program runs.
const TEXT_SINK = new Set(['cat', 'tee', 'dh', 'head', 'tail', 'wc', 'uniq', 'tr', 'cut', 'grep']) // none interprets stdin
const ASSIGN = /^[A-Za-z_]\w*=/
const UNSAFE_ENV = /^(?:PATH|BASH_ENV|ENV|IFS|SHELL|EDITOR|VISUAL|PAGER|PS4|PROMPT_COMMAND|SSH_ASKPASS|LD_\w*|DYLD_\w*|GIT_(?:EXEC_PATH|SSH\w*|ASKPASS|CONFIG\w*|EDITOR|PAGER|SEQUENCE_EDITOR|EXTERNAL_DIFF|PROXY_COMMAND|TEMPLATE_DIR))$/
const PATH_ARG = '\u0002', QUOTED_TEXT = '\u0001' // placeholders, see dropQuoted
const ENV_VALUE = /^(?:[\w./:@+,%=~\u0001\u0002-]|'[^']*'|"[^"$`\\]*")*$/ // no expansion, no `$(`, no backtick
// Index of the command word past safe leading assignments, or -1 when one of them is unsafe.
function cmdIndex(w: string[]): number {
  let k = 0
  for (; k < w.length && ASSIGN.test(w[k]!); k++) { const e = w[k]!.indexOf('='); if (UNSAFE_ENV.test(w[k]!.slice(0, e)) || !ENV_VALUE.test(w[k]!.slice(e + 1))) return -1 }
  return k
}
// `git [-C <dir>]... <verb>`: the verb word, or the empty string.
function gitVerb(w: string[]): string {
  let i = 1
  while (w[i] === '-C' && w[i + 1] !== undefined && !/`|\$\(/.test(w[i + 1]!) && w[i + 1] !== QUOTED_TEXT) i += 2
  return w[i] ?? ''
}
function isSink(all: string[]): boolean {
  const k = cmdIndex(all)
  if (k < 0) return false
  const w = all.slice(k)
  return TEXT_SINK.has(w[0] ?? '') || (w[0] === 'git' && (gitVerb(w) === 'commit' || gitVerb(w) === 'tag')) ||
    (w[0] === 'gh' && (w[1] === 'pr' || w[1] === 'issue') && ['create', 'edit', 'comment'].includes(w[2] ?? ''))
}
const sinkText = (s: string) => isSink(s.trim().split(/\s+/))
// One rule, no list of tricks: if any word outside quotes is an interpreter or a way to run or swap a command (a shell,
// eval / source / `.` / exec / xargs / ssh / env / command / builtin / hash / enable / trap / read / `printf -v`, a function
// or alias, a new PATH), nothing is removed and the whole command stays analyzed. Cost accepted: a commit chained to
// `bash x.sh` with clone text in the message asks. A quoted one-word string still counts (`"bash" <<EOF`); empty quote
// pairs and backslashes are dropped first (`ba''sh`, `b\ash`).
const RUNNER = /(?<![\w.-])(?:(?:bash|sh|zsh|dash|ksh|fish|python[\w.]*|node|deno|bun|perl|ruby|php|eval|source|exec|xargs|ssh|env|command|builtin|hash|enable|trap|read|alias|unalias|function|make|[gmn]?awk|sed|rbash|ksh93|t?csh|lua[\w.]*|pwsh|powershell|tclsh|busybox|expect|tsx|ts-node|bunx|npx|pnpx|uvx|pipx|nohup|sudo|doas|timeout|nice|ionice|setsid|watch|stdbuf|time|strace|ltrace|chroot|unshare|flock|script|parallel|at|batch|su)(?![\w.-])|PATH=|printf[ \t]+-\w*v)|\w[ \t]*\([ \t]*\)/
// The text outside quoted strings; a quoted one-word string stays, an unclosed quote leaves the rest visible. One pass.
function visible(t: string): string {
  const s = t.replace(/''|""/g, '')
  let o = ''
  for (let i = 0; i < s.length; i++) {
    const c = s[i]!
    if (c !== "'" && c !== '"') { o += c; continue }
    let j = i + 1
    if (c === "'") j = s.indexOf("'", j)
    else { while (j < s.length && s[j] !== '"') j += s[j] === '\\' ? 2 : 1; if (j >= s.length) j = -1 }
    if (j < 0) { o += s.slice(i); break }
    const body = s.slice(i + 1, j)
    o += /^[\w.-]+$/.test(body) ? body : '\u0003' // a marker keeps a quoted command word visible to dotRisky
    i = j
  }
  return o.replace(/\\/g, '')
}
// A whole-word `.` is `source` unless the segment's command is one where `.` is only a path (`git add .`, `ls .`, `go build .`).
const DOT_PATH = new Set(['git', 'ls', 'cd', 'find', 'cp', 'mv', 'du', 'tar', 'rsync', 'grep', 'rg', 'diff', 'go', 'rm', 'chmod', 'chown', 'cat', 'stat', 'tree'])
const DOT_SKIP = /^(?:then|do|else|elif|if|while|until|time|!)$/
// Also a command word that is a path (`./x.sh`, `/bin/sh`, `~/x`), a variable or a quoted string runs something written in the
// same command, and so does `find -exec`. Cost accepted: text written to a file and run by ANOTHER command is not seen.
// The one structural rule on top: any file write (`>`, `>>`, `tee FILE`; not /dev/null, /dev/stderr or `2>&1`) in a command with
// a word outside the short text and read list (`git` only with a plain subcommand) keeps everything analyzed: the written
// file may be run by that word (`npm run`, `go run`, `make`, `docker build`, `git y`). Cost accepted: write a file and run
// `go test` or `make` or `npm` in the SAME command, and the text cites a clone, and it asks.
const SHORT_OK = new Set(['cat', 'tee', 'echo', 'printf', 'mkdir', 'cd', 'ls', 'dh', 'head', 'tail', 'wc', 'sort', 'uniq', 'tr', 'cut', 'grep', 'rg', 'diff', 'test', '[', '[[', 'true', 'false',
  'pwd', 'date', 'stat', 'touch', 'chmod', 'chown', 'cp', 'mv', 'rm', 'basename', 'dirname', 'readlink', 'realpath', 'which', 'sleep', ''])
const GIT_PLAIN = new Set(['commit', 'tag', 'add', 'status', 'diff', 'log', 'show', 'checkout', 'switch', 'branch', 'stash', 'restore', 'reset', 'rev-parse', 'ls-files'])
const shortOk = (w: string[], k: number) => w[k] === 'git' ? GIT_PLAIN.has(gitVerb(w.slice(k))) : SHORT_OK.has(w[k] ?? '')
function writesFile(w: string[], k: number): boolean {
  const lost = (t: string | undefined) => t !== undefined && t !== '' && !t.startsWith('&') && !/^\/dev\/(?:null|stderr)$/.test(t)
  for (let j = 0; j < w.length; j++) {
    const m = /^[\d&]*>>?(.*)$/.exec(w[j]!)
    if (m) { if (lost(m[1] || w[j + 1])) return true }
    else if (j > k && w[k] === 'tee' && !w[j]!.startsWith('-') && lost(w[j])) return true
  }
  return false
}
function dotRisky(v: string): boolean {
  const segs = v.split(/[;|\n(){}]|(?<![<>])&(?!>)/).map(seg => { // `2>&1` and `&>f` are redirections, not separators
    const w = seg.trim().split(/\s+/)
    let k = 0 // the command word: past assignments, keywords and redirections (`> f` takes its target)
    for (; k < w.length; k++) {
      const x = w[k]!
      if (ASSIGN.test(x) || DOT_SKIP.test(x)) continue
      if (/^[\d&]*[<>]/.test(x)) { if (/^[\d&]*[<>]+$/.test(x)) k++; continue }
      break
    }
    return { w, k }
  })
  const writes = segs.some(s => writesFile(s.w, s.k))
  const delims = new Set([...v.matchAll(/<<-?[ \t]*([\w.-]+)/g)].map(m => m[1]!)) // a heredoc terminator line is no command
  for (const { w, k } of segs) {
    const c = w[k] ?? ''
    if (w.length === 1 && delims.has(c)) continue
    if (writes && !shortOk(w, k)) return true
    if (/^(?:\.{1,2}\/|\/|~\/|\$|\u0003)/.test(c)) return true
    if (c === 'find' && w.some(x => /^-(?:exec|execdir|ok|okdir)$/.test(x))) return true
    if (w.includes('.') && !DOT_PATH.has(c)) return true
    // a command that only reads or writes text may take paths; any other command given a path may run it (a redirection target is no argument)
    if (!KNOWN_TEXT.has(c)) for (let j = k + 1; j < w.length; j++) {
      const x = w[j]!
      if (/^\d*[<>]+$/.test(x)) j++
      else if (!/^\d*[<>]/.test(x) && /^(?:\.{1,2}\/|\/|~\/|\$)/.test(x)) return true
    }
  }
  return false
}
const KNOWN_TEXT = new Set(['git', 'gh', 'dh', 'cat', 'tee', 'ls', 'cd', 'go', 'find', 'cp', 'mv', 'mkdir', 'rm', 'echo', 'printf', 'head', 'tail', 'wc', 'sort', 'uniq', 'tr', 'cut', 'grep', 'rg',
  'diff', 'test', '[', '[[', 'true', 'false', 'pwd', 'sleep', 'date', 'which', 'stat', 'tree', 'chmod', 'chown', 'touch', 'basename', 'dirname', 'readlink', 'realpath', ''])
// A write into `.git`, `.husky` or a gitconfig is run by git itself (a hook, `core.fsmonitor`), so even `git status` is not safe
// after it. Read on the raw text, because a quoted destination is only a marker in the text above.
const GIT_STATE = /(?:^|\/)(?:\.git|\.husky)(?:\/|$)|(?:^|\/)\.?gitconfig$|(?:^|\/)\.gitattributes$/
function writesGitState(t: string): boolean {
  for (const seg of t.split(/[;&|\n]/)) {
    const w = seg.trim().split(/\s+/).map(x => x.replace(/["']/g, ''))
    for (let j = 0; j < w.length; j++) {
      const x = w[j]!, m = /^\d*>>?(.*)$/.exec(x)
      if (m) { if (GIT_STATE.test(m[1] || w[j + 1] || '')) return true }
      else if (x === 'tee') for (let i = j + 1; i < w.length; i++) if (!w[i]!.startsWith('-') && GIT_STATE.test(w[i]!)) return true
    }
  }
  return false
}
const risky = (s: string) => { const v = visible(s); return RUNNER.test(v) || dotRisky(v) }
// Replaces each quoted string that holds no expansion (no backtick, backslash or `$(`) by one placeholder word, so the words keep
// their places: PATH_ARG when it is literal or only `$NAME` / `${NAME}` (fine as the argument of `git -C`), QUOTED_TEXT otherwise.
// An odd one stays and is rejected by the caller. One pass.
function dropQuoted(s: string): string {
  let o = ''
  for (let i = 0; i < s.length; i++) {
    const c = s[i]!
    if (c === "'") { const j = s.indexOf("'", i + 1); if (j >= 0) { o += PATH_ARG; i = j; continue } }
    else if (c === '"') {
      let j = i + 1
      while (j < s.length && s[j] !== '"' && s[j] !== '\\' && s[j] !== '`' && !(s[j] === '$' && s[j + 1] === '(')) j++
      if (s[j] === '"') { o += /^(?:[^$]|\$\w+|\$\{\w+\})*$/.test(s.slice(i + 1, j)) ? PATH_ARG : QUOTED_TEXT; i = j; continue }
    }
    o += c
  }
  return o
}
// Only a quoted delimiter is a heredoc: its body is never expanded. An unquoted one (`<<EOF`, `$[1<<2]`) is left analyzed.
const HEREDOC = /(?<!<)<<(?!<)-?[ \t]*(?:'([^'\n]+)'|"([^"\n]+)")/g
const HEREDOC_OP = /(?<!<)<<(?!<)/g
// One simple command or a pipeline of sinks, after any `;` / `&&` / `||` (the earlier commands stay analyzed as text).
function heredocPrefixOk(prefix: string): boolean {
  const p = dropQuoted(prefix.replace(/(?<!\d)\d*>&\d+/g, '')).replace(/&&/g, ';')
  if (/['"`\\{}()&]|\$[('"[]|[<>]\(/.test(p)) return false
  const last = p.split(/;|\|\|/).pop()!
  return last.split('|').every(sinkText)
}
// What follows the delimiter: redirections to a path (quoted or not, `$VAR` / `${VAR}`) and pipes into sinks only.
const REDIR = /(?<!\d)\d*>>?[ \t]*(?:"(?:[^"$`\\]|\$\{\w+\}|\$\w+)*"|'[^']*'|(?:[^\s;&|`()<>$'"\\]|\$\{\w+\}|\$\w+)*)/g
function heredocRestOk(rest: string): boolean {
  const r = rest.replace(/(?<!\d)\d*>&\d+/g, '').replace(REDIR, '')
  return !/[;&`()<>\\]|\$[({'"]/.test(r) && r.split('|').slice(1).every(sinkText)
}
// A `$'` or `$"` outside quotes counts the same (the quote readers below do not follow their escapes). A word-start `#` (line start, or after space, tab or any of `; | & ( ) { } < >`, a superset on purpose: `${#x}` counts too) outside quotes and outside heredoc bodies. A comment can hide a
// quote, which desyncs every quote reader below, so one comment turns all removal off. Before the first `#` the quote
// state is exact. A quoted-delimiter body is skipped (markdown `# title` is text); an unterminated one counts as a comment.
const HEREDOC_AT = /<<(?!<)(-?)[ \t]*(?:'([^'\n]+)'|"([^"\n]+)")/y
const HEREDOC_UNQUOTED = /<<(?!<)-?[ \t]*(?=[^\s'"])/y // an unquoted delimiter expands the body, which can hold a nested `<<'X'` that is not one
function hasComment(cmd: string): boolean {
  const lines = cmd.split('\n')
  let q = ''
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]!, pend: [string, boolean][] = []
    for (let k = 0; k < line.length; k++) {
      const c = line[k]!
      if (c === '\\' && q !== "'") k++
      else if (c === '<' && line[k - 1] !== '<' && (q === '' || (q === '"' && /\$\(cat[ \t]+$/.test(line.slice(Math.max(0, k - 40), k))))) {
        HEREDOC_AT.lastIndex = k
        const m = HEREDOC_AT.exec(line)
        if (m) { pend.push([m[2] ?? m[3]!, m[1] === '-']); k += m[0].length - 1 }
        else { HEREDOC_UNQUOTED.lastIndex = k; if (HEREDOC_UNQUOTED.test(line)) return true }
      } else if (q === '"' && (c === '`' || (c === '$' && line[k + 1] === '(' && !/^\$\(cat[ \t]+<<-?[ \t]*['"]/.test(line.slice(k, k + 40))))) return true // a substitution inside double quotes has its own quoting, which is not followed here (the usual `-m "$(cat <<'EOF'` is)
      else if (!q && c === '$' && (line[k + 1] === "'" || line[k + 1] === '"')) return true // `$'a\'b'`: ANSI-C and translated quotes escape differently, so the quote tracking cannot be trusted
      else if (q) { if (c === q) q = '' } else if (c === "'" || c === '"') q = c
      else if (c === '#' && (k === 0 || ' \t;|&(){}<>'.includes(line[k - 1]!))) return true
    }
    for (const [d, dash] of pend) {
      let j = i + 1
      while (j < lines.length && (dash ? lines[j]!.replace(/^\t+/, '') : lines[j]) !== d) j++
      if (j >= lines.length) return true
      i = j
    }
  }
  return false
}
function stripHeredocs(cmd: string): string {
  if (!cmd.includes('<<')) return cmd
  const lines = cmd.split('\n'), out: string[] = []
  let q = '', budget = lines.length * 2 + 100 // body scans are bounded overall: linear on adversarial input
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]!, inQuote = q !== '', cont = i > 0 && lines[i - 1]!.endsWith('\\')
    out.push(line)
    for (let k = 0; k < line.length; k++) {
      const c = line[k]!
      if (c === '\\' && q !== "'") k++
      else if (q) { if (c === q) q = '' } else if (c === "'" || c === '"') q = c
    }
    if (inQuote || q || cont || !line.includes('<<') || budget < 0) continue
    const ms = [...line.matchAll(HEREDOC)], m = ms[0]
    if (!m || ms.length !== 1 || (line.match(HEREDOC_OP)?.length ?? 0) !== 1) continue
    if (!heredocPrefixOk(line.slice(0, m.index)) || !heredocRestOk(line.slice(m.index + m[0].length))) continue
    const delim = m[1] ?? m[2], dash = m[0].startsWith('<<-')
    let j = i + 1
    for (; j < lines.length && (dash ? lines[j]!.replace(/^\t+/, '') : lines[j]) !== delim; j++) budget--
    if (j >= lines.length) continue // no terminator: keep the text
    out.push(lines[j]!)
    i = j
  }
  return out.join('\n')
}

type Word = { s: number; e: number; q: boolean } // q: one quoted string with no expansion inside
type Seg = { w: Word[]; op: string }
// Splits on unquoted `; & | newline`; undefined (analyze everything) on a backslash, backtick, `$(`, `$'`, `<(`, an open quote or CR.
function lexSegments(c: string): Seg[] | undefined {
  const segs: Seg[] = []
  let cur: Word[] = [], ws = -1, wq = false
  const end = (i: number) => { if (ws >= 0) { cur.push({ s: ws, e: i, q: wq }); ws = -1 } }
  const touch = (i: number, q: boolean) => { if (ws < 0) { ws = i; wq = q } else wq = false }
  for (let i = 0; i < c.length; i++) {
    const ch = c[i]!, nx = c[i + 1]
    if (ch === ' ' || ch === '\t') end(i)
    else if (ch === '#' && (ws < 0 || '(){}<>;&|'.includes(c[i - 1]!))) return undefined // a comment: what follows is not what bash runs, analyze everything
    else if ((ch === '&' && (c[i - 1] === '>' || c[i - 1] === '<' || nx === '>')) || (ch === '|' && c[i - 1] === '>')) touch(i, false) // `2>&1`, `&>`, `>|` are redirections
    else if (ch === ';' || ch === '&' || ch === '|' || ch === '\n') {
      end(i)
      let j = i + 1
      if (ch !== '\n') while (j < c.length && ';&|'.includes(c[j]!)) j++
      segs.push({ w: cur, op: c.slice(i, j) }); cur = []; i = j - 1
    } else if (ch === '\\' || ch === '`' || ch === '\r' || (ch === '$' && nx !== undefined && "('\"".includes(nx)) || ((ch === '<' || ch === '>') && nx === '(')) return undefined
    else if (ch === "'") { const j = c.indexOf("'", i + 1); if (j < 0) return undefined; touch(i, true); i = j }
    else if (ch === '"') {
      let j = i + 1, safe = true
      for (; j < c.length && c[j] !== '"'; j++) {
        const d = c[j]!
        if (d === '\\') j++ // `\"`, `\\`, `\$`: a literal character
        else if (d === '`' || (d === '$' && c[j + 1] === '(')) return undefined
        else if (d === '$') { const v = /^\$(?:\w+|\{\w+\})/.exec(c.slice(j, j + 80)); if (v) j += v[0].length - 1; else safe = false } // `$X`, `${X}` are text; `${X:-..}`, `$!` are not
      }
      if (j >= c.length) return undefined
      touch(i, safe); i = j
    } else touch(i, false)
  }
  end(c.length); segs.push({ w: cur, op: '' })
  return segs
}
// A quoted value that is text: `$X`, `${X}` and escapes are fine, `$(`, a backtick or `${X:-..}` are not (disjoint alternatives, linear).
const QV = `'[^']*'|"(?:[^"$\\\\]|\\\\.|\\$\\w+|\\$\\{\\w+\\})*"`
// The usual commit / PR text, `-m "$(cat <<'EOF'` ... `EOF` newline `)"`: only `cat`, a quoted delimiter, the first line equal to
// the delimiter ends it and `)"` follows at once; the value after a git commit / gh pr|issue create|edit|comment flag becomes `''`.
// Any other shape is left alone (analyzed). One scan per heredoc, and the first failure stops the pass.
const MSG_OPEN = /(?<![\w.-])(?:-[a-zA-Z]*m|--message|-b|--body)[ \t]+(?=("\$\(cat[ \t]+<<(-?)(?:'([\w.-]+)'|"([\w.-]+)")\n))/g
const TEXT_CMD = (all: string[]) => {
  const k = cmdIndex(all), w = all.slice(Math.max(k, 0))
  return k >= 0 && ((w[0] === 'git' && gitVerb(w) === 'commit') || (w[0] === 'gh' && (w[1] === 'pr' || w[1] === 'issue') && ['create', 'edit', 'comment'].includes(w[2] ?? '')))
}
function msgHeredocs(cmd: string): string {
  if (!cmd.includes('$(cat')) return cmd
  let res = '', prev = 0
  MSG_OPEN.lastIndex = 0
  for (let m = MSG_OPEN.exec(cmd); m; m = MSG_OPEN.exec(cmd)) {
    const vq = m.index + m[0].length, d = m[3] ?? m[4], dash = m[2] === "-"
    // the command before the flag: the last 300 chars, cut at the last separator, one simple command with balanced quotes
    const have = m.index - prev, win = have >= 300 ? cmd.slice(m.index - 300, m.index) : res.slice(-(300 - have)) + cmd.slice(prev, m.index) // O(300) per match, accepted or not
    const cut = Math.max(win.lastIndexOf(';'), win.lastIndexOf('&'), win.lastIndexOf('|'), win.lastIndexOf('\n'))
    const seg = dropQuoted(cut < 0 && win.length >= 300 ? '?' : win.slice(cut + 1))
    if (/['"`$]/.test(seg) || !TEXT_CMD(seg.trim().split(/\s+/))) continue
    let p = vq + m[1]!.length, end = -1
    for (;;) {
      const nl = cmd.indexOf('\n', p), line = cmd.slice(p, nl < 0 ? cmd.length : nl)
      if ((dash ? line.replace(/^\t+/, '') : line) === d) { end = p + line.length; break }
      if (nl < 0) break
      p = nl + 1
    }
    if (end < 0 || !cmd.startsWith('\n)"', end)) break
    res += cmd.slice(prev, vq) + "''"; prev = end + 3; MSG_OPEN.lastIndex = prev
  }
  return res + cmd.slice(prev)
}

// Quoted, expansion-free values of echo / printf / dh memory write / git commit -m / gh pr|issue --body --title become `''`.
function blankText(c: string): string {
  const segs = lexSegments(c)
  if (!segs) return c
  const cut: Word[] = []
  const wordsOf = (sg: Seg) => { const r = sg.w.map(x => c.slice(x.s, x.e)); const k = cmdIndex(r); return { r, k: k < 0 ? r.length : k } }
  segs.forEach((sg, si) => {
    const { r, k } = wordsOf(sg), w = sg.w
    // `-m "x"` (the value is the next word) or glued, `--message="x"` / `-m"x"`: only the quoted part is cut
    const value = (flags: RegExp, glued: RegExp, from: number) => {
      for (let x = from; x < w.length; x++) {
        const g = glued.exec(r[x]!)
        if (g) cut.push({ s: w[x]!.s + g[1]!.length, e: w[x]!.e, q: true })
        else if (flags.test(r[x]!) && x + 1 < w.length && w[x + 1]!.q) { cut.push(w[x + 1]!); x++ }
      }
    }
    const piped = () => { // the text may flow only into commands that never interpret stdin
      for (let j = si; /^\|&?$/.test(segs[j]!.op); ) { const n = wordsOf(segs[++j]!); if (!isSink(n.r)) return false }
      return true
    }
    const cmd = r[k]
    if ((cmd === 'echo' || cmd === 'printf') && piped()) cut.push(...w.slice(k + 1).filter(x => x.q))
    else if (cmd === 'dh' && r[k + 1] === 'memory' && r[k + 2] === 'write') cut.push(...w.slice(k + 3).filter(x => x.q))
    else if (cmd === 'git') { let x = k + 1; while (r[x] === '-C') x += 2; if (r[x] === 'commit') value(/^(-[a-zA-Z]*m|--message)$/, new RegExp(`^(--message=|-[a-zA-Z]*m)(${QV})$`), x + 1) }
    else if (cmd === 'gh' && ((r[k + 1] === 'pr' && ['create', 'edit', 'comment'].includes(r[k + 2]!)) || (r[k + 1] === 'issue' && ['create', 'comment'].includes(r[k + 2]!)))) value(/^(-b|--body|-t|--title)$/, new RegExp(`^(--body=|--title=|-b|-t)(${QV})$`), k + 3)
  })
  let res = '', prev = 0
  for (const x of cut) { res += c.slice(prev, x.s) + "''"; prev = x.e }
  return res + c.slice(prev)
}

// `s.replace(/'[^']*'|"(?:\\.|[^"\\])*"/g, f)` in one pass: that regex is quadratic on an unclosed quote. When a start fails (no closer, or a
// `\` before a line break or the end), every later start before that point fails the same way, so it is skipped.
function mapQuoted(s: string, f: (m: string) => string): string {
  let o = '', sqDead = false, dqFail = -1
  for (let i = 0; i < s.length; i++) {
    const c = s[i]!
    let j = -1
    if (c === "'" && !sqDead) { j = s.indexOf("'", i + 1); if (j < 0) sqDead = true }
    else if (c === '"' && i >= dqFail) {
      j = i + 1
      while (j < s.length && s[j] !== '"') {
        if (s[j] !== '\\') j++
        else if (j + 1 >= s.length || /[\n\r\u2028\u2029]/.test(s[j + 1]!)) { dqFail = j >= s.length ? Infinity : j + 1; j = -1; break }
        else j += 2
      }
      if (j >= s.length) { dqFail = Infinity; j = -1 }
    }
    if (j < 0) { o += c; continue }
    o += f(s.slice(i, j + 1)); i = j
  }
  return o
}
export function cloneAsk(command: string, powershell = false): string | undefined {
  if (!powershell && !hasComment(command)) { const text = blankText(stripHeredocs(msgHeredocs(command))); if (!risky(text) && !(text !== command && writesGitState(command))) command = text }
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
  const runtime = runtimeDownload(command, powershell)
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
// Kit subagents are already denied these forms; this adds a prompt for the main session and non-kit agents only.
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

// The name for the deny message: `gh pr merge`, `git push`, or just `gh` / `git`.
function verbOf(text: string, ghHit: boolean): string {
  if (!ghHit) return `git ${WRITE.find(x => x.re.test(text))?.w ?? ''}`.trim()
  const words = text.slice(text.search(GH) + 2).split(/\s+/).filter(x => /^[a-z][\w-]*$/.test(x))
  return ['gh', ...(words[0] === 'api' ? ['api'] : words.slice(0, 2))].join(' ')
}

// The matched verb ('gh pr merge', 'git push', 'gh'), or undefined when the command is not denied.
// `powershell`: the backtick is an ignored escape there, so it is removed and no exception applies (PRD 2.3).
export function ghWriteVerb(command: string, powershell = false): string | undefined {
  const lc = command.toLowerCase()
  const cur = lc.replace(powershell ? /\\/g : /\\\\/g, '/').replace(powershell ? /['"`]/g : /[\\'"]/g, '')
  // Bash: also the text with every backslash removed, since a backtick substitution drops one backslash layer first.
  const texts = powershell ? [cur] : [lc.replace(/[\\'"]/g, ''), cur]
  const hit = (t: string) => GIT.test(t) && WRITE.some(x => x.re.test(t))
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

// PRD-027 R6: who may run it, and no retry, no workaround. `unknown` = the agentId has no recorded type.
export const GH_MSG = (verb: string, unknown: boolean) => `dev-harness: \`${verb}\` é uma escrita remota.${unknown ? ' Negado porque o tipo do subagente é desconhecido (unknown subagent type).' : ''} Só o release-manager ou a sessão principal pode rodá-lo. Não tente de novo nem contorne; avise o Coordinator. Para busca de texto, use a ferramenta Grep.`

// The deny for a Bash call, or undefined. Kit subagents (dh:) other than release-manager and unknown ids are
// denied on a match; the main session (no agentId) and non-kit subagents are not.
export function ghDenied(command: string, agentId: unknown, type: string | undefined, unreadable = false, powershell = false): { verb: string; unknown: boolean } | undefined {
  if (!agentId) return undefined
  if (type !== undefined && (type === 'dh:release-manager' || !type.startsWith('dh:'))) return undefined
  const verb = unreadable ? 'comando ilegível' : ghWriteVerb(command, powershell)
  return verb ? { verb, unknown: type === undefined } : undefined
}
