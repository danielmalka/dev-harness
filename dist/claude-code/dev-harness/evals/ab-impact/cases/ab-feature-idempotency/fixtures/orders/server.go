// Package orders serves the order API.
package orders

import (
	"encoding/json"
	"fmt"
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
}

// NewServer returns the HTTP handler with an empty in-memory store.
func NewServer() http.Handler {
	s := &server{orders: []Order{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", s.create)
	mux.HandleFunc("GET /orders", s.list)
	return mux
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil || o.Item == "" || o.Quantity < 1 {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	o.ID = fmt.Sprintf("ord-%d", len(s.orders)+1)
	s.orders = append(s.orders, o)
	s.mu.Unlock()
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
