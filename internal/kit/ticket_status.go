package kit

import "strings"

// Ticket and PRD header reading for the status drift check (PRD-012, R19). Moved here from the
// removed internal/dashboard (card 313, 0.56.0); the mod keeps a TS twin in status-drift.ts.
var (
	headerStatusRow  = lazyRe(`(?m)^\|\s*Status\s*\|\s*([^|]+)\|`)
	headerStatusBold = lazyRe(`\*\*Status:?\*\*:?\s*([^\n]+)`)
	ticketPRDField   = lazyRe(`(?m)^\|\s*(?:Story / PRD|PRD \(RF-[^)]*\))\s*\|\s*([^|]+)\|`)
	ticketPRDID      = lazyRe(`PRD-\d+`)
)

// PRDStatus returns the lowercased header Status of a PRD (or ticket) markdown, or "".
func PRDStatus(md string) string {
	if m := headerStatusRow().FindStringSubmatch(md); m != nil {
		return strings.TrimSpace(strings.ToLower(m[1]))
	}
	if m := headerStatusBold().FindStringSubmatch(md); m != nil {
		return strings.TrimSpace(strings.ToLower(m[1]))
	}
	return ""
}

// TaskStatus mirrors taskStatus in adapters/claude-code/plugin/hooks/lib/gate.ts: done, blocked or open.
// Shared fixture: testdata/status-cases.json.
func TaskStatus(md string) string {
	s := PRDStatus(md)
	switch {
	case strings.HasPrefix(s, "conclu"), strings.HasPrefix(s, "pronta, entregue"), strings.HasPrefix(s, "done"):
		return "done"
	case strings.HasPrefix(s, "bloque"):
		return "blocked"
	}
	return "open"
}

// PRDLink returns the PRD id a ticket links to, or "" ("fora"/"nenhum" or no PRD-n).
func PRDLink(md string) string {
	m := ticketPRDField().FindStringSubmatch(md)
	if m == nil {
		return ""
	}
	v := strings.TrimSpace(strings.ToLower(m[1]))
	if strings.HasPrefix(v, "fora") || strings.HasPrefix(v, "nenhum") {
		return ""
	}
	return ticketPRDID().FindString(m[1])
}
