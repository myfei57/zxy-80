package verifycase

import (
	"path/filepath"
	"testing"

	"sync"

	"genset/internal/audit"
	"genset/internal/breaker"
	"genset/internal/gov"
	"genset/internal/load"
	"genset/internal/lube"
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

func TestDgcConcurrentLoadShare(t *testing.T) {
	s := newStore(t)
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(s)
	l := lube.NewService(a, s, st)
	sy := gensync.NewService(a, s, st, m)
	b := breaker.NewService(l, sy, a, s, st, m)
	g := gov.NewService(sy, a, s, st, m)
	lo := load.NewService(b, g, a, s, st, m)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for j := 0; j < 60; j++ {
				lo.ApplyShare("A", float64((seed+j)%9))
				g.RegisterShare("B", float64((seed+j)%7))
				_ = lo.ShareTotal()
				_ = g.ShareTotal()
			}
		}(i)
	}
	wg.Wait()
}
