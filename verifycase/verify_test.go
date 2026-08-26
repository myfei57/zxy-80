package verifycase

import (
	"path/filepath"
	"testing"

	"genset/internal/audit"
	"genset/internal/breaker"
	"genset/internal/gov"
	"genset/internal/load"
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

func TestDgcLoadAfterBreaker(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	sy := sync.NewService(a, s, st, m)
	b := breaker.NewService(l, sy, a, s, st, m)
	g := gov.NewService(sy, a, s, st, m)
	lo := load.NewService(b, g, a, s, st, m)
	if err := lo.Adjust("A"); err == nil {
		t.Fatalf("load adjust before breaker close must be rejected")
	}
	if err := sy.Persist("A"); err != nil {
		t.Fatal(err)
	}
	sy.BusReady("A", true)
	if err := b.Close("A"); err != nil {
		t.Fatal(err)
	}
	if err := lo.Adjust("A"); err != nil {
		t.Fatalf("load adjust after breaker close must succeed: %v", err)
	}
	if err := lo.ReParallel("A"); err != nil {
		t.Fatalf("re-parallel load adjust must succeed: %v", err)
	}
}
