// Text is not a download (CLONE-ASK, issue #54). `stripText` drops the text a command only prints or stores (a heredoc body, a
// quoted message or argument) so that the clone ask in gh-guard.ts looks at what runs. Fail-safe by design: any doubt returns
// the command unchanged. Bash only. No I/O.
// shortcut: text written to a file in one command and run by ANOTHER command (`cat > x.sh <<'EOF'`, later `bash x.sh`) is
// not seen; a runner or a path command in the same command turns the removal off, and a clone inside the later command still asks.
// Commands whose stdin is data, never code. `git` and `gh` are not here as plain receivers: an alias or an extension
// runs the body (`git -c alias.y='!bash' y`), so only the exact text subcommands count (`git commit|tag`, `gh pr|issue
// create|edit|comment`). `git -c` (a config alias) fails the match, and so does anything but `-C <dir>` before the subcommand.
// A plain `NAME=value` before the command is fine, unless the name or the value can change which program runs.
const TEXT_SINK = new Set(['cat', 'tee', 'dh', 'head', 'tail', 'wc', 'tr', 'cut', 'grep']) // only read stdin and print: no output file argument (`uniq IN OUT`, `sort -o`), no program option (`sort --compress-program`)
const ASSIGN = /^[A-Za-z_]\w*=/
const UNSAFE_ENV = /^(?:PATH|BASH_ENV|ENV|IFS|SHELL|EDITOR|VISUAL|PAGER|PS4|PROMPT_COMMAND|BROWSER|GH_EDITOR|GH_PAGER|GH_BROWSER|SSH_ASKPASS|LD_\w*|DYLD_\w*|GIT_(?:EXEC_PATH|SSH\w*|ASKPASS|CONFIG\w*|EDITOR|PAGER|SEQUENCE_EDITOR|EXTERNAL_DIFF|PROXY_COMMAND|TEMPLATE_DIR))$/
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
// A `/` glued before or after the word makes it a path part (`internal/time`, `src/env`), not a command; a path as the COMMAND is dotRisky's.
const RUNNER =/(?<![\w./-])(?:(?:bash|sh|zsh|dash|ksh|fish|python[\w.]*|node|deno|bun|perl|ruby|php|eval|source|exec|xargs|ssh|env|command|builtin|hash|enable|trap|read|alias|unalias|function|make|[gmn]?awk|sed|rbash|ksh93|t?csh|lua[\w.]*|pwsh|powershell|tclsh|busybox|expect|tsx|ts-node|bunx|npx|pnpx|uvx|pipx|julia|Rscript|R|java|jshell|groovy|kotlin|scala|clojure|sqlite3|psql|mysql|osascript|gdb|lldb|ghci|irb|pry|nu|elvish|xonsh|ex|vim|vi|ed|emacs|m4|nohup|sudo|doas|timeout|nice|ionice|setsid|watch|stdbuf|time|strace|ltrace|chroot|unshare|flock|script|parallel|at|batch|su)(?![\w./-])|PATH=|printf[ \t]+-\w*v)|\w[ \t]*\([ \t]*\)/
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
// a word outside the short text and read list (`git` never is in it) keeps everything analyzed: the written
// file may be run by that word (`npm run`, `go run`, `make`, `docker build`, `git y`). Cost accepted: write a file and run
// `go test` or `make` or `npm` in the SAME command, and the text cites a clone, and it asks.
const SHORT_OK = new Set(['cat', 'tee', 'echo', 'printf', 'mkdir', 'ls', 'head', 'tail', 'wc', 'tr', 'cut', 'grep', 'diff', 'test', '[', '[[', 'true', 'false',
  'pwd', 'date', 'stat', 'touch', 'chmod', 'chown', 'cp', 'mv', 'rm', 'basename', 'dirname', 'readlink', 'realpath', 'which', 'sleep', ''])
// `git` is not in the list: any verb runs configured helpers (a hook, a clean filter, `core.fsmonitor`, a textconv, `gpg.program`).
// `dh` only for the subcommands that print or store text: the others run git inside (`pacote-cego`, `build`), and `core.fsmonitor` written in
// the same command would run. `triagem` also reads a diff through git: accepted, it is the owner's own flow (a risk left open).
const shortOk = (w: string[], k: number) => w[k] === 'dh' ? w[k + 1] === 'memory' || w[k + 1] === 'triagem' : SHORT_OK.has(w[k] ?? '')
// Output redirections read on the whole text, before any split: `>f` `>>f` `N>f` `&>f` `>|f` `>&f`; `>&N` and `>&-` are descriptors.
const REDIRECT = /(?:&|(?<!\d)\d*)(?:>&|>>?\|?)[ \t]*([^\s;|&<>()]*)/g
const redirectsToFile = (v: string) => [...v.matchAll(REDIRECT)].some(m => m[1] !== '' && !/^(?:\d+-?|-)$/.test(m[1]!) && !/^\/dev\/(?:null|stderr)$/.test(m[1]!))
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
  const writes = redirectsToFile(v) || segs.some(({ w, k }) => w[k] === 'tee' && w.slice(k + 1).some(x => x !== '' && !x.startsWith('-') && !/^\/dev\/(?:null|stderr)$/.test(x)))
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
const KNOWN_TEXT = new Set(['git', 'gh', 'dh', 'cat', 'tee', 'ls', 'cd', 'go', 'find', 'cp', 'mv', 'mkdir', 'rm', 'echo', 'printf', 'head', 'tail', 'wc', 'tr', 'cut', 'grep',
  'diff', 'test', '[', '[[', 'true', 'false', 'pwd', 'sleep', 'date', 'which', 'stat', 'tree', 'chmod', 'chown', 'touch', 'basename', 'dirname', 'readlink', 'realpath', ''])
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
      if (s[j] === '"') { o += /^(?:[^$]|\$\w|\$\{\w+\})*$/.test(s.slice(i + 1, j)) ? PATH_ARG : QUOTED_TEXT; i = j; continue }
    }
    o += c
  }
  return o
}
// Only a quoted delimiter is a heredoc: its body is never expanded. An unquoted one (`<<EOF`, `$[1<<2]`) is left analyzed.
// The delimiter is the whole word: exactly one quoted segment with nothing glued after it (`<<'A'B` ends at `AB`), else it is no heredoc here.
const HEREDOC = /(?<!<)<<(?!<)-?[ \t]*(?:'([^'\n\\$`\s"]+)'|"([^"\n\\$`\s']+)")(?=$|[ \t;|&<>()])/g
const HEREDOC_OP = /(?<!<)<<(?!<)/g
// One simple command or a pipeline of sinks, after any `;` / `&&` / `||` (the earlier commands stay analyzed as text).
function heredocPrefixOk(prefix: string): boolean {
  const p = dropQuoted(prefix.replace(/(?<!\d)\d*>&\d+/g, '')).replace(/&&/g, ';')
  if (/['"`\\{}()&]|\$[('"[]|[<>]\(/.test(p)) return false
  const last = p.split(/;|\|\|/).pop()!
  return last.split('|').every(sinkText)
}
// What follows the delimiter: redirections to a path (quoted or not, `$VAR` / `${VAR}`) and pipes into sinks only.
const REDIR = /(?<!\d)\d*>>?[ \t]*(?:"(?:[^"$`\\]|\$\{\w+\}|\$\w)*"|'[^']*'|(?:[^\s;&|`()<>$'"\\]|\$\{\w+\}|\$\w)*)/g
function heredocRestOk(rest: string): boolean {
  const r = rest.replace(/(?<!\d)\d*>&\d+/g, '').replace(REDIR, '')
  return !/[;&`()<>\\]|\$[({'"]/.test(r) && r.split('|').slice(1).every(sinkText)
}
// A `$'` or `$"` outside quotes counts the same (the quote readers below do not follow their escapes). A word-start `#` (line start, or after space, tab or any of `; | & ( ) { } < >`, a superset on purpose: `${#x}` counts too) outside quotes and outside heredoc bodies. A comment can hide a
// quote, which desyncs every quote reader below, so one comment turns all removal off. Before the first `#` the quote
// state is exact. A quoted-delimiter body is skipped (markdown `# title` is text); an unterminated one counts as a comment.
const HEREDOC_AT = /<<(?!<)(-?)[ \t]*(?:'([^'\n\\$`\s"]+)'|"([^"\n\\$`\s']+)")(?=$|[ \t;|&<>()])/y
const HEREDOC_UNQUOTED = /<<(?!<)-?[ \t]*(?=\S)/y // any other delimiter word (unquoted, glued text, `<<\A`) expands or ends elsewhere: all removal off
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
const QV = `'[^']*'|"(?:[^"$\\\\]|\\\\.|\\$\\w|\\$\\{\\w+\\})*"`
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
    const textArgs = (from: number) => w.slice(from).filter((x, i) => x.q && !/^[\d&]*[<>]+[|&]?$/.test(r[from + i - 1] ?? '')) // a redirection target is no text
    const cmd = r[k]
    if ((cmd === 'echo' || cmd === 'printf') && piped()) cut.push(...textArgs(k + 1))
    else if (cmd === 'dh' && r[k + 1] === 'memory' && r[k + 2] === 'write') cut.push(...textArgs(k + 3))
    else if (cmd === 'git') { let x = k + 1; while (r[x] === '-C') x += 2; if (r[x] === 'commit') value(/^(-[a-zA-Z]*m|--message)$/, new RegExp(`^(--message=|-[a-zA-Z]*m)(${QV})$`), x + 1) }
    else if (cmd === 'gh' && ((r[k + 1] === 'pr' && ['create', 'edit', 'comment'].includes(r[k + 2]!)) || (r[k + 1] === 'issue' && ['create', 'comment'].includes(r[k + 2]!)))) value(/^(-b|--body|-t|--title)$/, new RegExp(`^(--body=|--title=|-b|-t)(${QV})$`), k + 3)
  })
  let res = '', prev = 0
  for (const x of cut) { res += c.slice(prev, x.s) + "''"; prev = x.e }
  return res + c.slice(prev)
}

// `s.replace(/'[^']*'|"(?:\\.|[^"\\])*"/g, f)` in one pass: that regex is quadratic on an unclosed quote. When a start fails (no closer, or a
// `\` before a line break or the end), every later start before that point fails the same way, so it is skipped.
export function mapQuoted(s: string, f: (m: string) => string): string {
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
// The command without its inert text, or the command itself when anything is doubtful (a comment, odd quoting, a runner).
// A quoted heredoc that is still there with a body (its receiver was not text, or it could not be read) has a body that no reader
// above understands: a nested `<<'X'` in it was cut out as if it were real. A removed one is an opener followed at once by its terminator.
function liveHeredoc(text: string): boolean {
  if (!text.includes('<<')) return false
  const lines = text.split('\n')
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]!
    if (!line.includes('<<')) continue
    const ms = [...line.matchAll(HEREDOC)]
    if (ms.length !== (line.match(HEREDOC_OP)?.length ?? 0) || ms.length > 1) return true
    const m = ms[0]
    if (m && (m[0].startsWith('<<-') ? lines[i + 1]?.replace(/^\t+/, '') : lines[i + 1]) !== (m[1] ?? m[2])) return true
  }
  return false
}
// FIX-204. A leading `python3 -` / `node -` heredoc (quoted delimiter) is data when its body imports from the list and holds
// nothing that runs or builds code, even in a string; `os`, `system`, `modules` count only as import or attribute.
// shortcut: a name glued at run time (`x['constr' + 'uctor']`) is not seen; the check is for accidents, not evasion.
const SCRIPT_OPEN = /^[ \t]*(?:cd [\w./~-]+[ \t]*&&[ \t]*)?(?:python3?|(node))(?:[ \t]+-(?:[ \t]+[\w./~:=,@%+-]+)*)?[ \t]*<<[ \t]*(['"])([\w.-]+)\2(?:[ \t]*(?:2>&1|[12]?>>?[ \t]*[\w./~-]+))?[ \t]*\n/
const word = (alt: string) => new RegExp(`(?<![\\p{L}\\p{N}_])(?:${alt})(?![\\p{L}\\p{N}_])`, 'u') // `execução` is not `exec`
const RUNS_CODE = /<<|__|\r|\._/
// Python: builtins that run code or reach a name by string, frame attributes, and two names no prose uses.
const PY_WORD = word('exec|eval|getattr|setattr|globals|locals|vars|Formatter|get_field|subprocess|importlib|[fg]_(?:back|builtins|globals|locals|frame)|tb_frame')
const OUTSIDE = 'os|posix\\w*|nt|subprocess|system|popen|spawn\\w*|fork\\w*|exec\\w*|modules|builtins|importlib|attrgetter|methodcaller'
// Attribute or object use, a builtin call, a class pattern (it reads attributes with no dot) and the PEP 263 coding line.
const PY_USE = new RegExp(`\\.[\\s\\\\]*(?:sys|${OUTSIDE})(?![\\p{L}\\p{N}_])|(?<![\\p{L}\\p{N}_])(?:os\\.[\\p{L}_]|(?<!\\.)compile\\s*\\(|breakpoint\\s*\\(|case\\s+[\\w.]+\\s*\\()`, 'u')
const PY_CODING = /^(?:.*\n)?[ \t\f]*#.*coding[:=]/
// Names the listed modules expose that are modules outside the list, or lead out of it.
const PY_NOT_IMPORTED = word(`${OUTSIDE}|_\\w*|posixpath|ntpath|genericpath|codecs|functools|operator|types|glob|fnmatch|copyreg|abc|enum|grp|pwd|monitoring`)
// Node globals that reach code, a `fetch` call (a download), and `\u` escapes, which spell identifiers.
const NODE_WORD = word('eval|Function|constructor|process|child_process|Reflect|globalThis|global|module')
const NODE_USE = /\\u|(?<![\p{L}\p{N}_])fetch\s*\(/u
const PY_MOD = '(?:re|json|sys|io|pathlib|textwrap|datetime|hashlib|collections|itertools|string|html|csv|difflib|unicodedata)'
const PY_IMPORT = new RegExp(`^[ \\t]*(?:import ${PY_MOD}(?:[ \\t]*,[ \\t]*${PY_MOD})*|from ${PY_MOD} import [\\w, ]+)$`)
const NODE_REQUIRE = /\s*\(\s*(['"])(?:node:)?(?:fs|path)\1\s*\)/y
function textOnly(body: string, node: boolean): boolean {
  const b = body.normalize('NFKC') // python reads a fullwidth `exec` as `exec`
  if (RUNS_CODE.test(b)) return false
  if (!node) return !PY_WORD.test(b) && !PY_USE.test(b) && !PY_CODING.test(b) && b.split('\n').every(l => {
    if (!/\bimport\b/.test(l)) return true
    return PY_IMPORT.test(l) && !(l.trimStart().startsWith('from') && PY_NOT_IMPORTED.test(l.split(/\bimport\b/)[1]!))
  })
  return !NODE_WORD.test(b) && !NODE_USE.test(b) && !/\bimport\b/.test(b) &&
    [...b.matchAll(/\brequire\b/g)].every(m => { NODE_REQUIRE.lastIndex = m.index! + 7; return NODE_REQUIRE.test(b) })
}
// The script without its body: gh-guard reads the rest alone. `inert`: no substitution, escape or open quote, runs no file (`>f;`).
export function textScript(cmd: string): { rest: string; inert: boolean } | undefined {
  const m = SCRIPT_OPEN.exec(cmd)
  if (!m) return
  const lines = cmd.slice(m[0].length).split('\n'), end = lines.indexOf(m[3]!)
  if (end < 0 || !textOnly(lines.slice(0, end).join('\n'), !!m[1])) return
  const rest = lines.slice(end + 1).join('\n')
  return { rest, inert: !rest.trim() || (!/\\|`|\$\(|\$\{[\s|]|[<>]\(/.test(rest) && !!lexSegments(rest) && !risky(`>f;\n${rest}`)) }
}
// FIX-204. `<rev>:<path>` as an argument of `git [-C <dir>]... show` names a local object, not `host:path`. Only what can
// change what `git` is undoes it (here, and a `.` that is not a path); `env git` or `xargs git` is no `git` segment.
const SWAPS_GIT = /(?<![\w./-])(?:alias|function|hash|enable|eval|source|builtin|trap)(?![\w./-])|PATH\+?=|\w[ \t]*\([ \t]*\)/
const REV_PATH = /^(?:(?!@\{)[\w.~^/@-])+:(?!\/\/)[\w./@+-]+$/
function dropShowRevs(c: string): string {
  if (!c.includes('show')) return c
  const segs = lexSegments(c)
  if (!segs) return c
  let res = '', prev = 0
  for (const { w } of segs) {
    const r = w.map(x => c.slice(x.s, x.e))
    let k = cmdIndex(r)
    if (r.includes('.') && !DOT_PATH.has(r[k]!)) return c
    if (k < 0 || r[k++] !== 'git') continue
    while (r[k] === '-C') k += 2
    if (r[k] !== 'show') continue
    for (k++; k < r.length; k++) if (REV_PATH.test(r[k]!.replace(/^(['"])(.*)\1$/, '$2')) && !/[<>]/.test(r[k - 1]!)) { res += c.slice(prev, w[k]!.s) + "''"; prev = w[k]!.e }
  }
  res += c.slice(prev)
  return SWAPS_GIT.test(visible(res)) ? c : res // read without the dropped names (`HEAD:eval`)
}
export const stripText = (command: string): string => dropShowRevs(dropInertText(command))
function dropInertText(command: string): string {
  if (hasComment(command)) return command
  const text = blankText(stripHeredocs(msgHeredocs(command)))
  return risky(text) || liveHeredoc(text) ? command : text
}
