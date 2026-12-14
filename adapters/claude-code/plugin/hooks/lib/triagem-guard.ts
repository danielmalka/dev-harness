// PRD-037 R19: the triagem subcommand of `dh` writes TRIAGE.md and the blind pack, so only the main session runs it. Same model
// as the remote-write guard: a short rule on the command text, no parser, no I/O. `dh pacote-cego conferir` (the verifier's check) is not matched.
// ponytail: any text naming `dh triagem` is denied to a subagent, quoted or not; the main session runs it. A false positive is a deny, never a leak.
const TRIAGEM = /(?<![A-Za-z0-9_-])dh(?:\.exe|\.cmd)?['"]?\s+['"]?triagem(?![A-Za-z0-9_-])/i

export const TRIAGEM_MSG = 'dev-harness: `dh triagem` grava o TRIAGE.md e o pacote cego: só a sessão principal o roda. Não tente de novo nem contorne; avise o Coordinator.'

// The deny for a shell command, or undefined. Any call with an agentId is a subagent; the main session has none.
export function triagemDenied(command: string, agentId: unknown): string | undefined {
  if (!agentId) return undefined
  return TRIAGEM.test(command.replace(/\\\r?\n/g, ' ')) ? TRIAGEM_MSG : undefined
}
