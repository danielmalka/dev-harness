package stock

import (
	"errors"
	"testing"
)

func TestReserveTakesUnits(t *testing.T) {
	s := NewStore(map[string]int{"caneca": 5})
	if err := Reserve(s, "caneca", 2); err != nil || s.Level("caneca") != 3 {
		t.Fatalf("err=%v level=%d", err, s.Level("caneca"))
	}
}

func TestReserveRefusesMoreThanAvailable(t *testing.T) {
	s := NewStore(map[string]int{"caneca": 3})
	if err := Reserve(s, "caneca", 4); !errors.Is(err, ErrInsufficient) || s.Level("caneca") != 3 {
		t.Fatalf("err=%v level=%d", err, s.Level("caneca"))
	}
}

func TestReserveRejectsNonPositiveUnits(t *testing.T) {
	if err := Reserve(NewStore(nil), "caneca", 0); err == nil {
		t.Fatal("want an error")
	}
}

func TestLevelReportsRead(t *testing.T) {
	s := NewStore(map[string]int{"caneca": 3})
	var sku string
	var level int
	s.onLevel = func(k string, n int) { sku, level = k, n }
	if got := s.Level("caneca"); got != 3 || sku != "caneca" || level != 3 {
		t.Fatalf("Level=%d, callback saw sku=%q level=%d, want 3, \"caneca\", 3", got, sku, level)
	}
}
