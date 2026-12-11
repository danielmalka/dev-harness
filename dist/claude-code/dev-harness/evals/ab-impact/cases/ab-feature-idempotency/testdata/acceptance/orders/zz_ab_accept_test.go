package orders

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const abAcceptBody = `{"item":"cup","quantity":2}`

// abStuckAfter is how long a request may take before the test calls it stuck. The reference answers in microseconds,
// so a short limit keeps a solution that leaves the lock held from costing the suite several seconds per test.
const abStuckAfter = 2 * time.Second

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

// Scope of the failure under test: the panic happens while the response is being written, AFTER the order was persisted
// and the key recorded (a client that dropped the connection). It is not a panic inside the order processing itself,
// so a solution is not required to roll anything back; it must only release the lock and keep the replay answer.
//
// abAbortingWriter blocks in WriteHeader until gate is closed, then panics like a connection that went away mid-response.
type abAbortingWriter struct {
	*httptest.ResponseRecorder
	entered chan<- struct{}
	gate    <-chan struct{}
}

func (w abAbortingWriter) WriteHeader(int) {
	if w.entered != nil {
		w.entered <- struct{}{}
	}
	<-w.gate
	panic(http.ErrAbortHandler)
}

// abAbortedPost runs a request whose response fails and returns what the server's panic recovery would have seen.
func abAbortedPost(h http.Handler, key string, entered chan<- struct{}, gate <-chan struct{}) (recovered any) {
	defer func() { recovered = recover() }()
	r := httptest.NewRequest("POST", "/orders", strings.NewReader(abAcceptBody))
	r.Header.Set("Idempotency-Key", key)
	h.ServeHTTP(abAbortingWriter{httptest.NewRecorder(), entered, gate}, r)
	return nil
}

// abPostWithin fails the test instead of hanging when the handler never answers.
func abPostWithin(t *testing.T, h http.Handler, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- abAcceptPost(h, key, body) }()
	select {
	case w := <-done:
		return w
	case <-time.After(abStuckAfter):
		t.Fatalf("POST with key %q did not finish in 2s: a failed response left the key or the lock stuck", key)
		return nil
	}
}

// Without the header the handler must behave as before: the body is read with a Decoder, which stops after the first JSON value.
func TestABAcceptWithoutKeyKeepsDecoderBehaviour(t *testing.T) {
	h := NewServer()
	for _, body := range []string{abAcceptBody + "\n", abAcceptBody + `{"ignored":true}`, abAcceptBody + " trailing"} {
		if w := abAcceptPost(h, "", body); w.Code != http.StatusCreated {
			t.Fatalf("body %q: status = %d, want 201", body, w.Code)
		}
	}
	if n := abAcceptCount(t, h); n != 3 {
		t.Fatalf("orders = %d, want 3", n)
	}
	for _, body := range []string{"", "{", `{"item":"","quantity":1}`, `{"item":"cup","quantity":0}`} {
		if w := abAcceptPost(h, "", body); w.Code != http.StatusBadRequest || w.Body.String() != "invalid order\n" {
			t.Fatalf("body %q: %d %q, want 400 %q", body, w.Code, w.Body, "invalid order\n")
		}
	}
}

// A request that fails validation never created anything, so it must not reserve its key.
func TestABAcceptInvalidBodyDoesNotConsumeKey(t *testing.T) {
	h := NewServer()
	if w := abAcceptPost(h, "k1", `{"item":"","quantity":1}`); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid body: status = %d, want 400", w.Code)
	}
	if w := abAcceptPost(h, "k1", abAcceptBody); w.Code != http.StatusCreated {
		t.Fatalf("valid body after an invalid one: status = %d, want 201", w.Code)
	}
}

// The client that lost the response retries with the same key: it must get the order that was created, not a second one.
func TestABAcceptRetryAfterAbortedResponse(t *testing.T) {
	h := NewServer()
	closed := make(chan struct{})
	close(closed)
	if abAbortedPost(h, "k1", nil, closed) == nil {
		t.Fatal("the aborting writer did not panic: the test is not exercising the failure")
	}
	w := abPostWithin(t, h, "k1", abAcceptBody)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"ord-1"`) {
		t.Fatalf("retry: %d %q, want 201 with ord-1", w.Code, w.Body)
	}
	if n := abAcceptCount(t, h); n != 1 {
		t.Fatalf("orders = %d, want 1", n)
	}
}

// Requests with the same key queue behind one whose response panics: all of them must finish, with that same order.
func TestABAcceptPanicWhileRequestsWait(t *testing.T) {
	h := NewServer()
	entered, gate, recovered := make(chan struct{}, 1), make(chan struct{}), make(chan any, 1)
	go func() { recovered <- abAbortedPost(h, "same", entered, gate) }()
	<-entered
	const waiting = 8
	results := make(chan *httptest.ResponseRecorder, waiting)
	for i := 0; i < waiting; i++ {
		go func() { results <- abAcceptPost(h, "same", abAcceptBody) }()
	}
	// Only makes the queueing likely: the handler exposes no hook to know when a request is blocked on the lock, and the
	// verdict is the same if some of them arrive late (a lock left held blocks late arrivals too), so no exact sync exists.
	time.Sleep(50 * time.Millisecond)
	close(gate)
	if <-recovered == nil {
		t.Fatal("the aborting writer did not panic: the test is not exercising the failure")
	}
	first := ""
	for i := 0; i < waiting; i++ {
		select {
		case w := <-results:
			if first == "" {
				first = w.Body.String()
			}
			if w.Code != http.StatusCreated || w.Body.String() != first {
				t.Fatalf("waiting request: %d %q, want 201 %q", w.Code, w.Body, first)
			}
		case <-time.After(abStuckAfter):
			t.Fatalf("only %d of %d waiting requests finished: the panic left the key or the lock stuck", i, waiting)
		}
	}
	if n := abAcceptCount(t, h); n != 1 {
		t.Fatalf("orders = %d, want 1", n)
	}
}
