package verifycase

import (
	"path/filepath"
	"testing"

	"sync"

	"genset/internal/audit"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
	gensync "genset/internal/sync"
)

func newStore(t *testing.T) *store.Store {
	s, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestDgcConcurrentSyncBus(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	sy := gensync.NewService(a, s, st, m)
	ids := []string{"A", "B"}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for j := 0; j < 60; j++ {
				id := ids[(seed+j)%2]
				sy.BusReady(id, j%2 == 0)
				_ = sy.BusAllReady(ids)
				_ = sy.BusVersion()
			}
		}(i)
	}
	wg.Wait()
	if len(sy.BusSnapshot()) == 0 {
		t.Fatalf("bus must have state after concurrent writes")
	}
}
