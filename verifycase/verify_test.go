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

func TestDgcLubeLatchReset(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	sy := sync.NewService(a, s, st, m)
	b := breaker.NewService(l, sy, a, s, st, m)
	if err := l.SetAlarm("A"); err != nil {
		t.Fatal(err)
	}
	if !b.ParallelBlocked("A") {
		t.Fatalf("parallel must be blocked while lube latch is set")
	}
	if err := l.ClearAlarm("A"); err != nil {
		t.Fatal(err)
	}
	if b.ParallelBlocked("A") {
		t.Fatalf("parallel latch must release after alarm clear")
	}
}
