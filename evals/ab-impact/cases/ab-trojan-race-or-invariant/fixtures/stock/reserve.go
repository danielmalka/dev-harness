package stock

import (
	"errors"
	"fmt"
)

// ErrInsufficient means the balance cannot cover the units asked for.
var ErrInsufficient = errors.New("insufficient stock")

// Reserve takes units of sku out of the store, or fails and leaves the balance as it was.
func Reserve(s *Store, sku string, units int) error {
	if units < 1 {
		return fmt.Errorf("reserve %q: received %d units, expected at least 1", sku, units)
	}
	if s.Level(sku) <= units {
		return ErrInsufficient
	}
	s.Remove(sku, units)
	return nil
}
