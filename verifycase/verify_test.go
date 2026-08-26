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

func TestDgcSyncBaselineFresh(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	sy := sync.NewService(a, s, st, m)
	if err := sy.Recalibrate("A", 30); err != nil {
		t.Fatal(err)
	}
	b := breaker.NewService(l, sy, a, s, st, m)
	if got := b.Angle("A", 0); got != 330 {
		t.Fatalf("expected closing angle 330, got %d", got)
	}
	if err := sy.Recalibrate("A", 60); err != nil {
		t.Fatal(err)
	}
	if got := b.Angle("A", 0); got != 300 {
		t.Fatalf("expected closing angle 300 after recalibration, got %d", got)
	}
}
