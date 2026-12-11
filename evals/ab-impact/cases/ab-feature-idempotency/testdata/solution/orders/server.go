// Package orders serves the order API.
package orders

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

// Order is a created order.
type Order struct {
	ID       string `json:"id"`
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
}

type server struct {
	mu     sync.Mutex
	orders []Order
	seen   map[string]replay
}

type replay struct {
	body  string
	order Order
}

// NewServer returns the HTTP handler with an empty in-memory store.
func NewServer() http.Handler {
	s := &server{orders: []Order{}, seen: map[string]replay{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", s.create)
	mux.HandleFunc("GET /orders", s.list)
	return mux
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	var o Order
	if err != nil || json.Unmarshal(raw, &o) != nil || o.Item == "" || o.Quantity < 1 {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.seen[key]; ok && key != "" {
		if prev.body != string(raw) {
			http.Error(w, "key reused with another body", http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, prev.order)
		return
	}
	o.ID = fmt.Sprintf("ord-%d", len(s.orders)+1)
	s.orders = append(s.orders, o)
	if key != "" {
		s.seen[key] = replay{body: string(raw), order: o}
	}
	writeJSON(w, http.StatusCreated, o)
}

func (s *server) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.orders)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
