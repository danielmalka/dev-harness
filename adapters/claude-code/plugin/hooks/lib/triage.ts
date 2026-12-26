// Card 440 (ADR-020, skill `triage`): pure helpers of the triage hint. The mod never picks the level and denies nothing: it tells
// the session when a veto word or the owner's forced level is in the last request. A false positive only makes the check stricter.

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

// PRD-037 R28: only text the owner typed sets the request. A background-task notification and a message of another session
// are not it. origin.kind `peer` is read from the session transcript, not proven on the mod's prompt.submit event, so the text
// prefix of a cross-session message is the fallback (the transcript puts a header line before the tag).
const NOT_OWNER_KIND = new Set(['task-notification', 'peer'])
const CROSS_SESSION = /^\s*(?:Another Claude session sent a message:\s*)?<cross-session-message/
export const isOwnerPrompt = (text: unknown, kind: unknown): boolean => !NOT_OWNER_KIND.has(String(kind)) && !CROSS_SESSION.test(String(text ?? ''))
