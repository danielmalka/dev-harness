package catalog

import "time"

// StaleAfter is how long an item may go without a check before it is archived.
const StaleAfter = 90 * 24 * time.Hour

// ArchiveStale archives stale items and returns how many it archived.
func ArchiveStale(items []*Item, now time.Time) int {
	archived := 0
	for _, it := range items {
		if it.Archived {
			continue
		}
		if it.LastCheckAt == nil || now.Sub(*it.LastCheckAt) > StaleAfter {
			it.Archived = true
			archived++
		}
	}
	return archived
}
