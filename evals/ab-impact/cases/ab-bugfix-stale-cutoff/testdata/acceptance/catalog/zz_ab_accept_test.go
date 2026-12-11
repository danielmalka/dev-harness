package catalog

import (
	"testing"
	"time"
)

func TestABAcceptNeverChecked(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	fresh := &Item{ID: "fresh", CreatedAt: now.Add(-time.Hour)}
	almost := &Item{ID: "almost", CreatedAt: now.Add(-89 * 24 * time.Hour)}
	old := &Item{ID: "old", CreatedAt: now.Add(-91 * 24 * time.Hour)}
	if got := ArchiveStale([]*Item{fresh, almost, old}, now); got != 1 {
		t.Fatalf("archived = %d, want 1", got)
	}
	if fresh.Archived || almost.Archived || !old.Archived {
		t.Fatalf("fresh=%v almost=%v old=%v", fresh.Archived, almost.Archived, old.Archived)
	}
}

func TestABAcceptCheckWinsOverCreation(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	check := now.Add(-24 * time.Hour)
	it := &Item{ID: "checked", CreatedAt: now.Add(-400 * 24 * time.Hour), LastCheckAt: &check}
	if got := ArchiveStale([]*Item{it}, now); got != 0 || it.Archived {
		t.Fatalf("recently checked item was archived")
	}
}
