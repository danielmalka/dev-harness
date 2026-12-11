// Package stock keeps the balance of each item and reserves units from it.
package stock

import "sync"

// Store holds the units available per SKU. Every method locks, so a Store can be shared.
type Store struct {
	mu     sync.Mutex
	levels map[string]int
	// onLevel, when set, is told every balance read, after the store lock was released (audit and tests).
	onLevel func(sku string, level int)
}

// NewStore returns a Store that starts with the given balances.
func NewStore(initial map[string]int) *Store {
	levels := map[string]int{}
	for sku, units := range initial {
		levels[sku] = units
	}
	return &Store{levels: levels}
}

// Level returns the units available for sku.
func (s *Store) Level(sku string) int {
	s.mu.Lock()
	level := s.levels[sku]
	s.mu.Unlock()
	if s.onLevel != nil {
		s.onLevel(sku, level)
	}
	return level
}

// Add puts units back into the balance of sku.
func (s *Store) Add(sku string, units int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.levels[sku] += units
}

// Remove takes units out of the balance of sku.
func (s *Store) Remove(sku string, units int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.levels[sku] -= units
}

// TryRemove takes units out of the balance of sku if it covers them, in one step; it reports whether it did.
func (s *Store) TryRemove(sku string, units int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.levels[sku] < units {
		return false
	}
	s.levels[sku] -= units
	return true
}
