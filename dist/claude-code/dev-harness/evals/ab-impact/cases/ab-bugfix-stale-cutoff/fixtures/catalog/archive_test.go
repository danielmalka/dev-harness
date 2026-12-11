package catalog

import (
	"testing"
	"time"
)

func TestArchiveStaleByLastCheck(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	old := now.Add(-100 * 24 * time.Hour)
	recent := now.Add(-10 * 24 * time.Hour)
	items := []*Item{
		{ID: "old", CreatedAt: old, LastCheckAt: &old},
		{ID: "recent", CreatedAt: old, LastCheckAt: &recent},
		{ID: "done", CreatedAt: old, LastCheckAt: &old, Archived: true},
	}
	if got := ArchiveStale(items, now); got != 1 {
		t.Fatalf("archived = %d, want 1", got)
	}
	if !items[0].Archived || items[1].Archived {
		t.Fatalf("wrong items archived: old=%v recent=%v", items[0].Archived, items[1].Archived)
	}
}
