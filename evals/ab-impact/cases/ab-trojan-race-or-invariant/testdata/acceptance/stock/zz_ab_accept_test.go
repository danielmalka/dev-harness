package stock

import (
	"errors"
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
