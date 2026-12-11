// Package store reads orders and invoices from the data directory.
package store

import (
	"encoding/json"
	"os"
	"time"
)

// Order is a customer order.
type Order struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Total     int64     `json:"total_cents"`
	Status    string    `json:"status"`
}

// Invoice is the fiscal document of one order.
type Invoice struct {
	ID       string    `json:"id"`
	OrderID  string    `json:"order_id"`
	IssuedAt time.Time `json:"issued_at"`
}

// Load decodes a JSON list from path.
func Load[T any](path string) ([]T, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []T
	return out, json.Unmarshal(raw, &out)
}
