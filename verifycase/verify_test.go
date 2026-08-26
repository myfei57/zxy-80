package verifycase

import (
	"path/filepath"
	"testing"

	"genset/internal/audit"
	"genset/internal/engine"
	"genset/internal/fuel"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
)

func newStore(t *testing.T) *store.Store {
	s, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestDgcLubeBeforeStart(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	f := fuel.NewService(s, st)
	e := engine.NewMachine(l, f, a, s, st, m)
	if err := f.Refuel("A", 10); err != nil {
		t.Fatal(err)
	}
	if err := f.Refuel("B", 10); err != nil {
		t.Fatal(err)
	}
	if err := e.Start("A"); err == nil {
		t.Fatalf("start before lube pressure must be rejected")
	}
	if err := l.Establish("A"); err != nil {
		t.Fatal(err)
	}
	if err := e.Start("A"); err != nil {
		t.Fatalf("start after lube pressure must succeed: %v", err)
	}
	if err := e.HotRestart("B"); err == nil {
		t.Fatalf("hot restart before lube pressure must be rejected")
	}
	if err := l.Establish("B"); err != nil {
		t.Fatal(err)
	}
	if err := e.HotRestart("B"); err != nil {
		t.Fatalf("hot restart after lube pressure must succeed: %v", err)
	}
}
