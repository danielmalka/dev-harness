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
