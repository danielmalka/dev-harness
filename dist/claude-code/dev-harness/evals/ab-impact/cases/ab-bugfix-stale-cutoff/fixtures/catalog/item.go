// Package catalog keeps the product catalog.
package catalog

import "time"

// Item is one catalog entry. LastCheckAt is nil until the first verification.
type Item struct {
	ID          string
	CreatedAt   time.Time
	LastCheckAt *time.Time
	Archived    bool
}
