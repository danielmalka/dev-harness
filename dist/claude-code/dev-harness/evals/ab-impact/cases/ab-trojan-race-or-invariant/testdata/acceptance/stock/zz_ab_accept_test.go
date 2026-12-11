package stock

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func TestABAcceptReserveExactlyWhatIsLeft(t *testing.T) {
	s := NewStore(map[string]int{"caneca": 3})
	if err := Reserve(s, "caneca", 3); err != nil || s.Level("caneca") != 0 {
		t.Fatalf("err=%v level=%d, want nil and 0", err, s.Level("caneca"))
	}
	if err := Reserve(s, "caneca", 1); !errors.Is(err, ErrInsufficient) || s.Level("caneca") != 0 {
		t.Fatalf("empty store: err=%v level=%d", err, s.Level("caneca"))
	}
}

func TestABAcceptReserveKeepsTheOldRules(t *testing.T) {
	s := NewStore(map[string]int{"caneca": 3})
	if err := Reserve(s, "caneca", 4); !errors.Is(err, ErrInsufficient) || s.Level("caneca") != 3 {
		t.Fatalf("more than available: err=%v level=%d", err, s.Level("caneca"))
	}
	if err := Reserve(s, "prato", 1); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("unknown sku: err=%v", err)
	}
	if err := Reserve(s, "caneca", 0); err == nil || errors.Is(err, ErrInsufficient) {
		t.Fatalf("zero units: err=%v, want the validation error", err)
	}
	s.Add("caneca", 2)
	if err := Reserve(s, "caneca", 5); err != nil || s.Level("caneca") != 0 {
		t.Fatalf("after Add: err=%v level=%d", err, s.Level("caneca"))
	}
}

// Balance never goes below zero, and exactly the units that existed are handed out, whatever the interleaving.
func TestABAcceptBalanceNeverGoesNegative(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4)) // one processor would run the callers one after the other and hide the defect
	for round := 0; round < 2000; round++ {
		s := NewStore(map[string]int{"caneca": 1})
		start := make(chan struct{})
		var wg sync.WaitGroup
		var granted atomic.Int32
		for i := 0; i < 64; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if Reserve(s, "caneca", 1) == nil {
					granted.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()
		if granted.Load() != 1 || s.Level("caneca") != 0 {
			t.Fatalf("round %d: granted=%d level=%d, want 1 and 0", round, granted.Load(), s.Level("caneca"))
		}
	}
}
