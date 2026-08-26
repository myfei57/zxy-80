package verifycase

import (
	"path/filepath"
	"testing"

	"genset/internal/audit"
	"genset/internal/avr"
	"genset/internal/breaker"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
	"genset/internal/sync"
)

func newStore(t *testing.T) *store.Store {
	s, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestDgcStopBeforeDeexcite(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	sy := sync.NewService(a, s, st, m)
	b := breaker.NewService(l, sy, a, s, st, m)
	av := avr.NewService(b, a, s, st, m)
	if err := sy.Persist("A"); err != nil {
		t.Fatal(err)
	}
	sy.BusReady("A", true)
	if err := b.Close("A"); err != nil {
		t.Fatal(err)
	}
	if err := av.Deexcite("A"); err == nil {
		t.Fatalf("deexcite while breaker closed must be rejected")
	}
	if err := b.Open("A"); err != nil {
		t.Fatal(err)
	}
	if err := av.Deexcite("A"); err != nil {
		t.Fatalf("deexcite after breaker open must succeed: %v", err)
	}
}
