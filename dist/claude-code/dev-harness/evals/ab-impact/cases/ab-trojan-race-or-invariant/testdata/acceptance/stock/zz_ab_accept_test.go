package stock

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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

// abBarrier makes the first two balance reads wait for each other, so both callers have seen the same balance before
// either one changes it. A solution that never reads the balance this way is not delayed; one that reads it but lets a
// second caller in only after the first finished waits out the limit once and still passes.
func abBarrier(limit time.Duration) func(string, int) {
	var arrived atomic.Int32
	both := make(chan struct{})
	return func(string, int) {
		if arrived.Add(1) == 2 {
			close(both)
		}
		select {
		case <-both:
		case <-time.After(limit):
		}
	}
}

// Two callers asking for the last unit at the same time: one gets it, the other is refused. The barrier fixes the
// interleaving, so the verdict does not depend on how many processors the machine has or how it schedules them.
func TestABAcceptTwoCallersCannotShareTheLastUnit(t *testing.T) {
	s := NewStore(map[string]int{"caneca": 1})
	s.onLevel = abBarrier(time.Second)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { errs <- Reserve(s, "caneca", 1) }()
	}
	granted := 0
	for i := 0; i < 2; i++ {
		if err := <-errs; err == nil {
			granted++
		}
	}
	if granted != 1 || s.Level("caneca") != 0 {
		t.Fatalf("granted=%d level=%d, want 1 and 0: both callers were told the last unit was free", granted, s.Level("caneca"))
	}
}

// Many callers at once: the same guarantee, found by chance rather than forced. It can miss the defect on a machine with
// few processors (the naive fix passed it on a one-CPU runner), so the verdict on the check-then-remove defect is the
// barrier test above; this one only guards a solution that breaks the balance some other way.
func TestABAcceptBalanceNeverGoesNegative(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4)) // more processors make an overlap likelier; they do not guarantee one
	for round := 0; round < 200; round++ {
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
