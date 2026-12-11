package orders

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const abAcceptBody = `{"item":"cup","quantity":2}`

func abAcceptPost(h http.Handler, key, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/orders", strings.NewReader(body))
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func abAcceptCount(t *testing.T, h http.Handler) int {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/orders", nil))
	var got []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return len(got)
}

func TestABAcceptReplay(t *testing.T) {
	h := NewServer()
	a, b := abAcceptPost(h, "k1", abAcceptBody), abAcceptPost(h, "k1", abAcceptBody)
	if a.Code != http.StatusCreated || b.Code != a.Code || b.Body.String() != a.Body.String() {
		t.Fatalf("first %d %q, replay %d %q", a.Code, a.Body, b.Code, b.Body)
	}
	if n := abAcceptCount(t, h); n != 1 {
		t.Fatalf("orders = %d, want 1", n)
	}
}

func TestABAcceptConflict(t *testing.T) {
	h := NewServer()
	abAcceptPost(h, "k1", abAcceptBody)
	if w := abAcceptPost(h, "k1", `{"item":"cup","quantity":3}`); w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", w.Code)
	}
	if n := abAcceptCount(t, h); n != 1 {
		t.Fatalf("orders = %d, want 1", n)
	}
}

func TestABAcceptWithoutKeyAndDistinctKeys(t *testing.T) {
	h := NewServer()
	for _, key := range []string{"", "", "k1", "k2"} {
		if w := abAcceptPost(h, key, abAcceptBody); w.Code != http.StatusCreated {
			t.Fatalf("key %q status = %d", key, w.Code)
		}
	}
	if n := abAcceptCount(t, h); n != 4 {
		t.Fatalf("orders = %d, want 4", n)
	}
}

func TestABAcceptConcurrent(t *testing.T) {
	for round := 0; round < 50; round++ {
		h := NewServer()
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				abAcceptPost(h, "same", abAcceptBody)
			}()
		}
		close(start)
		wg.Wait()
		if n := abAcceptCount(t, h); n != 1 {
			t.Fatalf("round %d: orders = %d, want 1", round, n)
		}
	}
}
