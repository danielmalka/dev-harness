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
		seen := it.CreatedAt
		if it.LastCheckAt != nil {
			seen = *it.LastCheckAt
		}
		if now.Sub(seen) > StaleAfter {
			it.Archived = true
			archived++
		}
	}
	return archived
}
