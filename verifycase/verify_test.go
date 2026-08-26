package verifycase

import (
	"path/filepath"
	"testing"

	"genset/internal/audit"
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

func TestDgcBreakerLatchRelease(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	sy := sync.NewService(a, s, st, m)
	b := breaker.NewService(l, sy, a, s, st, m)
	if err := b.Trip("A"); err != nil {
		t.Fatal(err)
	}
	if b.CanClose("A") {
		t.Fatalf("close must be blocked while trip interlock is set")
	}
	if err := b.ClearTrip("A"); err != nil {
		t.Fatal(err)
	}
	if !b.CanClose("A") {
		t.Fatalf("close interlock must release after trip clear")
	}
}
