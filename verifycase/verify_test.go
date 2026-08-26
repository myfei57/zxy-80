package verifycase

import (
	"path/filepath"
	"testing"

	"genset/internal/audit"
	"genset/internal/gov"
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

func TestDgcGovAfterSyncCheck(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	sy := sync.NewService(a, s, st, m)
	g := gov.NewService(sy, a, s, st, m)
	if err := g.Adjust("A"); err == nil {
		t.Fatalf("governor adjust before freq check must be rejected")
	}
	if err := sy.CheckFreq("A"); err != nil {
		t.Fatal(err)
	}
	if err := g.Adjust("A"); err != nil {
		t.Fatalf("governor adjust after freq check must succeed: %v", err)
	}
	if err := g.Retry("A"); err != nil {
		t.Fatalf("governor retry after freq check must succeed: %v", err)
	}
}
