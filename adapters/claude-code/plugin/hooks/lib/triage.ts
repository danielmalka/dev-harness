// Card 440 (ADR-020, skill `triage`): pure helpers of the triage lock. The mod never picks the level; it forbids
// "simples" on a veto word, requires the blind brief when the level in force is simples, and rises on the diff.
// Every list below is a heuristic: a false positive makes the check stricter, never looser.

export type Veto = 'V1' | 'V2' | 'V3' | 'V4' | 'V8' | 'V9'
export type Force = 'simples' | 'completo'

const fold = (s: string): string => s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()

// Owner words per veto (PRD 440 section 3.2). V5, V6 and V7 are not read here: the verifier and the coordinator own them.
const VETO_WORDS: [Veto, RegExp][] = [
  ['V1', /\b(seguranca|security|autentica\w*|auth|credencia\w*|credentials?|segredos?|secrets?|tokens?|senhas?|passwords?|ssrf|upload|xss|csrf|injecao|injection)\b/],
  ['V2', /\b(migra\w*|esquemas?|schemas?|banco de dados|database|persist\w*|retencao|retention)\b/],
  ['V3', /\b(concorren\w*|concurren\w*|race condition|mutex(?:es)?|goroutines?|threads?|processos?|tmux|filas?|queues?|deadlock|ao mesmo tempo|paralel\w*|parallel)\b/],
  ['V4', /(?:\b(api|mcp|flags?|contrato|contract|hooks?|adr|prd|plan\.md|task\.md|skills?|formato de arquivo)\b|\.(?:agents|skills|commands)\/)/],
  ['V8', /\b(deploy\w*|dns|producao|production|infra\w*|dockerfile|docker|kubernetes|k8s|terraform|ci\/cd|publicar|release)\b/],
]

// ponytail: the force words are read anywhere in the prompt, so "nao e simples" still reads as simples; the risk is a looser level, never a skipped check.
export function parseForce(text: string): Force | undefined {
  const t = fold(text)
  if (/\b(?:fluxo\s+)?completo\b/.test(t)) return 'completo' // V9: completo wins when both words appear
  return /\bsimples\b/.test(t) ? 'simples' : undefined
}

export function detectVetoes(text: string): Veto[] {
  const t = fold(text)
  const found = VETO_WORDS.filter(([, re]) => re.test(t)).map(([v]) => v)
  return parseForce(text) === 'completo' ? [...found, 'V9'] : found
}

// `triage:` of project.yaml; anything but an explicit `off` is on (fail open).
export function readTriageSetting(projectYaml: string): 'on' | 'off' {
  return /^triage:\s*["']?off["']?\s*(?:#.*)?$/im.test(projectYaml) ? 'off' : 'on'
}

// The section the owner's prompt adds to the session, or undefined when the prompt says nothing about the level.
export function composeTriageSection(vetoes: readonly Veto[], force?: Force): string | undefined {
  if (force === 'completo') return 'Triagem (mod): o dono pediu o fluxo COMPLETO (V9). Siga o completo, sem rebaixar.'
  if (force === 'simples') {
    return vetoes.length
      ? `Triagem (mod): o dono forçou SIMPLES contra ${vetoes.join(', ')}. Respeite: avise em uma linha, registre a sobrescrita e não peça confirmação.`
      : undefined
  }
  return vetoes.length
    ? `Triagem (mod): SIMPLES PROIBIDO: ${vetoes.join(', ')} (palavras do pedido). Isso só proíbe o simples: perguntar e investigação seguem as regras 1 e 2.`
    : undefined
}

// ---- the TRIAGE.md row (skill `triage`, "Registro TRIAGE.md") ----

export type TriageRow = { at: number; level: string }
const ROW_LEVELS = ['investigacao', 'perguntar', 'simples', 'completo']
const STAMP = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/

// The LAST table line of the file, or undefined when it is the header, a separator, malformed (not 12 cells, bad UTC
// stamp, unknown level). Never falls back to an earlier row: the coordinator appends, so the last one is the truth.
export function lastTriageRow(md: string): TriageRow | undefined {
  const line = md.split('\n').map(l => l.trim()).filter(l => l.startsWith('|')).pop()
  if (!line || /^\|[\s|:-]+$/.test(line)) return undefined
  const cells = line.replace(/^\||\|$/g, '').split('|').map(c => c.trim())
  if (cells.length !== 12 || cells[0] === 'data') return undefined
  const [stamp = '', , proposed = '', final = ''] = cells
  const at = STAMP.test(stamp) ? Date.parse(stamp) : NaN
  if (Number.isNaN(at) || new Date(at).toISOString().slice(0, 19) + 'Z' !== stamp) return undefined
  const level = fold(final !== '—' ? final : proposed)
  return ROW_LEVELS.includes(level) ? { at, level } : undefined
}

// ---- the level in force ----

export type TriageState = {
  setting: 'on' | 'off'
  force?: Force
  vetoes: Veto[]
  submittedAt: number // ms of the last owner prompt; a TRIAGE.md row older than it does not count
  lockRose: boolean // the post-diff lock already rose in this cycle
  dispatched: Set<string> // agent names already dispatched in this cycle
}
export const freshTriage = (): TriageState => ({ setting: 'on', vetoes: [], submittedAt: 0, lockRose: false, dispatched: new Set() })

// A new request of the owner starts a new cycle: the flags of the old one never carry over (the level never descends within a cycle).
export function startCycle(s: TriageState, text: string, at: number): void {
  s.force = parseForce(text)
  s.vetoes = detectVetoes(text)
  s.submittedAt = at
  s.lockRose = false
  s.dispatched.clear()
}

const FULL_ONLY = new Set(['implementation-planner', 'architect', 'reviewer']) // only the completo flow uses them
export const agentName = (subagentType: unknown): string => String(subagentType ?? '').replace(/^.*:/, '')

export type InForce = { level: 'simples' | 'completo'; presumed: boolean; accepted: Veto[] }

// First rule that decides wins. The cycle facts (lock already rose, planner/architect/reviewer already dispatched)
// come BEFORE the owner's forced simples: the level never descends (PRD 440 section 3.3).
export function levelInForce(s: TriageState, row?: TriageRow): InForce {
  const done = (level: InForce['level'], accepted: Veto[] = []): InForce => ({ level, presumed: false, accepted })
  if (s.setting === 'off') return done('completo')
  if (s.force === 'completo') return done('completo')
  if (s.lockRose) return done('completo')
  if ([...s.dispatched].some(a => FULL_ONLY.has(a))) return done('completo')
  if (s.force === 'simples') return done('simples', s.vetoes)
  if (s.vetoes.length) return done('completo')
  if (row && row.at >= Math.floor(s.submittedAt / 1000) * 1000) {
    if (row.level === 'completo') return done('completo')
    if (row.level === 'simples') return done('simples')
  }
  return { level: 'simples', presumed: true, accepted: [] } // undecidable: the blind side
}

// ---- the blind brief ----

export const BRIEF_SECTIONS = ['## Pedido original', '## Critério de aceite', '## Base', '## Diff'] as const
// What must not reach the blind verifier: the builder's account, the plan, the coordinator's reasoning.
const LEAK = /(relat(?:o|orio) d[oa] builder|o builder (?:disse|relatou|reportou|informou)|plano aprovado|raciocinio d[oa] coordenador|(?:^|\n)##\s*(?:relato|relatorio|plano|raciocinio|contexto)\b)/

// undefined = the brief is valid; else the reason, quoting what is missing.
export function validateBlindBrief(prompt: unknown): string | undefined {
  const lines = String(prompt ?? '').split('\n').map(l => l.trimEnd())
  let from = 0
  const bodies: string[] = []
  const at: number[] = []
  for (const h of BRIEF_SECTIONS) {
    const i = lines.findIndex((l, n) => n >= from && l === h)
    if (i < 0) return `falta a seção "${h}" (ou ela está fora de ordem)`
    at.push(i)
    from = i + 1
  }
  for (const [k, h] of BRIEF_SECTIONS.entries()) {
    const body = lines.slice((at[k] ?? 0) + 1, at[k + 1] ?? lines.length).join('\n').trim()
    if (!body) return `a seção "${h}" está vazia`
    bodies.push(body)
  }
  if (briefBase(prompt) === undefined) return `a seção "## Base" precisa de uma referência simples do git (ex.: abc1234, main, HEAD~1), recebi "${(bodies[2] ?? '').split('\n')[0]}"`
  return LEAK.test(fold(lines.join('\n'))) ? 'o brief traz relato do builder, plano ou raciocínio do coordenador' : undefined
}

// The base revision named in `## Base`, or undefined when it is not a plain ref (never an option for git).
export function briefBase(prompt: unknown): string | undefined {
  const lines = String(prompt ?? '').split('\n').map(l => l.trimEnd())
  const i = lines.indexOf('## Base')
  const first = lines.slice(i + 1).find(l => l.trim() !== '')?.trim().replace(/^`|`$/g, '')
  return i >= 0 && first && /^[A-Za-z0-9][\w./~^@{}-]{0,99}$/.test(first) ? first : undefined
}

// ---- the post-diff lock ----

export type FileSig = { path: string; lines: number; kind: 'production' | 'text' | 'test' }
export type Signals = { files: FileSig[]; added: { path: string; line: string }[] }
export type Lock = { rises: boolean; reasons: string[] }

const TEST_PATH = /(^|\/)(tests?|__tests__|testdata|fixtures)\/|\.(test|spec)\.[a-z]+$|_test\.[a-z]+$|(^|\/)test_[^/]*\.py$/i
const TEXT_PATH = /\.(md|html?|txt)$|(^|\/)(\.gitignore|\.dockerignore|\.npmignore)$/i
export const kindOf = (path: string): FileSig['kind'] => TEST_PATH.test(path) ? 'test' : TEXT_PATH.test(path) ? 'text' : 'production'

// Path globs per veto (PRD 440 section 3.3, "O que a trava pós-diff checa").
const PATH_VETOES: [Veto, RegExp][] = [
  ['V2', /(^|\/)(migrations?|migrate|schemas?|prisma|alembic)\/|\.sql$|(^|\/)schema\.[a-z]+$/i],
  ['V4', /^(\.agents|\.skills|\.commands|\.claude-plugin|templates|profiles)\/|(^|\/)hooks\/|(^|\/)hooks\.json$|^docs\/contrato\.md$|(^|\/)(PLAN|TASK|PRD)[^/]*\.md$|^docs\/(prd|adr)\//],
  ['V8', /(^|\/)dockerfile|docker-compose|(^|\/)compose\.ya?ml$|^\.github\/workflows\/|\.(tf|tfvars)$|(^|\/)(terraform|k8s|kubernetes|helm|infra)\/|\.gitlab-ci\.yml$/i],
]
// Words in ADDED lines (credencial, token, exec, sql, spawn, mutex, goroutine).
const WORD_VETOES: [Veto, RegExp][] = [
  ['V1', /\b(credencia(?:l|is)|credentials?|tokens?|sql)\b/i],
  ['V3', /\b(exec(?:ve|file|sync)?|spawn\w*|mutex(?:es)?|goroutines?)\b/i],
]
export const PROD_FILES = 3, TEXT_FILES = 2, MAX_LINES = 40

// Rises when the diff passes a size ceiling or hits a veto the owner did not accept (criterion 12: an accepted veto never rises
// by itself; size and every other veto do).
export function lockFromDiff(s: Signals, accepted: readonly Veto[] = []): Lock {
  const reasons: string[] = []
  const sum = (kind: FileSig['kind']) => ({ n: s.files.filter(f => f.kind === kind).length, lines: s.files.filter(f => f.kind === kind).reduce((a, f) => a + f.lines, 0) })
  const prod = sum('production'), text = sum('text')
  if (prod.n > PROD_FILES || prod.lines > MAX_LINES) reasons.push(`produção: ${prod.n} arquivos, ${prod.lines} linhas (limite ${PROD_FILES} e ${MAX_LINES})`)
  if (text.n > TEXT_FILES || text.lines > MAX_LINES) reasons.push(`texto: ${text.n} arquivos, ${text.lines} linhas (limite ${TEXT_FILES} e ${MAX_LINES})`)
  const hit = (v: Veto, why: string) => { if (!accepted.includes(v)) reasons.push(`${v}: ${why}`) }
  for (const f of s.files) for (const [v, re] of PATH_VETOES) if (re.test(f.path)) hit(v, `caminho ${f.path}`)
  for (const a of s.added) for (const [v, re] of WORD_VETOES) { const m = re.exec(a.line); if (m) hit(v, `"${m[0]}" em ${a.path}`) }
  return { rises: reasons.length > 0, reasons: [...new Set(reasons)] }
}

// ---- reading the diff ----

export type Io = { run(argv: string[]): Promise<string | undefined>; read(path: string): Promise<string | undefined> }
const BIG = 256 * 1024

// `git diff --numstat <base>`, the added lines of `git diff -U0 <base>`, and the untracked files (read whole, as added).
// undefined when git does not answer (fail open). A binary file counts as one file with 0 lines; an untracked file above
// 256 KB counts as past the line ceiling instead of being read.
export async function diffSignals(base: string, root: string, io: Io): Promise<Signals | undefined> {
  if (!/^[A-Za-z0-9][\w./~^@{}-]{0,99}$/.test(base)) return undefined
  const git = (...a: string[]) => io.run(['git', '-C', root, ...a])
  const [num, patch, other] = [await git('diff', '--numstat', '--no-renames', base, '--'), await git('diff', '-U0', '--no-renames', base, '--'), await git('ls-files', '--others', '--exclude-standard')]
  if (num === undefined || patch === undefined) return undefined
  const files: FileSig[] = []
  for (const l of num.split('\n')) {
    const m = /^(\d+|-)\t(\d+|-)\t(.+)$/.exec(l)
    if (m) files.push({ path: m[3] ?? '', lines: (Number(m[1]) || 0) + (Number(m[2]) || 0), kind: kindOf(m[3] ?? '') })
  }
  const added: Signals['added'] = []
  let cur = ''
  for (const l of patch.split('\n')) {
    if (l.startsWith('+++ ')) cur = l.slice(4).replace(/\t.*$/, '').replace(/^b\//, '')
    else if (l.startsWith('+') && cur && cur !== '/dev/null') added.push({ path: cur, line: l.slice(1) })
  }
  for (const path of (other ?? '').split('\n').filter(Boolean)) {
    const body = await io.read(`${root}/${path}`)
    const size = body?.length ?? BIG
    files.push({ path, lines: size >= BIG ? 1000 : (body ?? '').replace(/\n$/, '') === '' ? 0 : (body ?? '').replace(/\n$/, '').split('\n').length, kind: kindOf(path) })
    if (body && size < BIG) for (const line of body.split('\n')) added.push({ path, line })
  }
  return { files, added }
}

// ---- the blind pack (card 440 phase 1, ADR-022): the verifier gets a 3-line pointer to a pack `dh pacote-cego` built ----

export type Pointer = { dir: string; manifest: string; mode: 'simples' | 'code' }
export type SavedPrompt = { sha: string; path: string }
const ABS = String.raw`(?:\/|[A-Za-z]:[\\/])`
const POINTER = new RegExp(String.raw`^Conferência cega\. Pacote: (${ABS}[^\n\r]*\S)\nMANIFEST sha256: ([0-9a-f]{64})\nModo: (simples|code)\n?$`)
const PACK_LINE = new RegExp(String.raw`^[ \t>*-]*Pacote cego:[ \t]*(${ABS}[^\n\r]*?)[ \t]*$`, 'm')

// A prompt that tries to be the pointer: such a prompt is always verified, whatever the level.
export const looksPointer = (prompt: unknown): boolean => /^[ \t]*Conferência cega\./m.test(String(prompt ?? ''))
export function parsePointer(prompt: unknown): Pointer | undefined {
  const m = POINTER.exec(String(prompt ?? ''))
  return m ? { dir: m[1] ?? '', manifest: m[2] ?? '', mode: m[3] as Pointer['mode'] } : undefined
}
// undefined = the prompt is exactly the pointer; else the reason.
export function validateBlindPointer(prompt: unknown): string | undefined {
  return parsePointer(prompt) ? undefined
    : 'o prompt não é exatamente o ponteiro de 3 linhas ("Conferência cega. Pacote: <dir absoluto>", "MANIFEST sha256: <64 hex>", "Modo: simples | code"), sem nenhuma outra linha'
}
// The pack folder a builder dispatch names in its `Pacote cego:` line (the snapshot key), or undefined.
export const packLine = (prompt: unknown): string | undefined => PACK_LINE.exec(String(prompt ?? ''))?.[1]

// The owner's prompts of the session, as the coordinator needs them for `iniciar --pedido-arquivo`: order, sha and path, never the text.
export function composePromptList(dir: string, prompts: readonly SavedPrompt[]): string | undefined {
  if (!prompts.length) return undefined
  return [`Pedidos do dono nesta sessão (pasta privada: ${dir}; pacote cego: \`dh pacote-cego iniciar --pasta ${dir} --pedido-arquivo <caminho> ...\`):`,
    ...prompts.map((p, i) => `${i + 1}. sha256 ${p.sha} · ${p.path}`)].join('\n')
}

export type PackIo = { read(path: string): Promise<string | undefined>; dh(args: string[]): Promise<{ code: number; out: string; err: string }> }

// The mod's proof at the verifier dispatch: the snapshot of the builder dispatch, `dh pacote-cego conferir` (MANIFEST, files,
// ANTES copy, parts, diff of now) and every part an owner prompt of this session. `why` set = deny; `base` = the sha of base.txt.
// A throw is the caller's to turn into a deny.
export async function verifyPack(p: Pointer, snapshot: string | undefined, session: ReadonlySet<string>, io: PackIo): Promise<{ why?: string; base?: string }> {
  if (snapshot === undefined) return { why: `não há snapshot do builder para ${p.dir} (o mod recarregou, ou o builder foi despachado sem a linha "Pacote cego: ${p.dir}", ou o pacote é novo depois do builder)` }
  if (await io.read(`${p.dir}/ANTES.sha256`) !== snapshot) return { why: 'pedido.md, criterio.md ou base.txt mudaram depois do despacho do builder (ANTES.sha256 diferente do snapshot)' }
  const r = await io.dh(['pacote-cego', 'conferir', p.dir, '--manifest', p.manifest])
  if (r.code !== 0) return { why: `dh pacote-cego conferir: ${(r.err.trim().split('\n')[0] ?? '') || `saída ${r.code}`}` }
  const shas = (await io.read(`${p.dir}/pedido.shas`) ?? '').split('\n').filter(Boolean)
  const alien = shas.findIndex(s => !session.has(s))
  if (!shas.length || alien >= 0) return { why: `a parte ${Math.max(alien, 0) + 1} do pedido.md não é um prompt do dono desta sessão (use os caminhos da seção dh:triage)` }
  const base = /^sha: ([0-9a-f]{40,64})$/m.exec(await io.read(`${p.dir}/base.txt`) ?? '')?.[1]
  return base ? { base } : { why: 'base.txt sem a linha "sha:"' }
}
