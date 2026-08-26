package breaker

import (
	"errors"
	"testing"

	"genset/internal/audit"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
	"genset/internal/sync"
)

func newService(t *testing.T) (*Service, *sync.Service) {
	t.Helper()
	st, err := store.New("")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	reg := state.New()
	m := metrics.New()
	a := audit.NewRegistry(st)
	l := lube.NewService(a, st, reg)
	sy := sync.NewService(a, st, reg, m)
	return NewService(l, sy, a, st, reg, m), sy
}

// Closing must be refused while the synchronizer state is not persisted.
// This is the guard against an out-of-phase close after a restart.
func TestCloseBlockedUntilSyncDurable(t *testing.T) {
	b, sy := newService(t)

	if b.Closed("A") {
		t.Fatalf("breaker should start open")
	}
	if sy.Durable("A") {
		t.Fatalf("sync state should not be durable before Persist")
	}

	if err := b.Close("A"); !errors.Is(err, ErrSyncNotDurable) {
		t.Fatalf("Close before sync persist: got %v, want %v", err, ErrSyncNotDurable)
	}
	if b.Closed("A") {
		t.Fatalf("breaker must not close while sync state is not durable")
	}
}

// Once the sync state is persisted, the close gate is satisfied and the
// breaker may close.
func TestCloseAllowedAfterSyncDurable(t *testing.T) {
	b, sy := newService(t)

	if err := sy.Persist("A"); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if !sy.Durable("A") {
		t.Fatalf("sync state must be durable after Persist")
	}
	if err := b.Close("A"); err != nil {
		t.Fatalf("Close after sync persist: %v", err)
	}
	if !b.Closed("A") {
		t.Fatalf("breaker should be closed after Close")
	}
}

// The durable flag must survive a store reload (restart), otherwise a
// hot-restart would close against a stale phase baseline.
func TestDurableSurvivesReload(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	reg := state.New()
	m := metrics.New()
	a := audit.NewRegistry(st)
	sy := sync.NewService(a, st, reg, m)

	if err := sy.Persist("A"); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if !sy.Durable("A") {
		t.Fatalf("Durable must be true after Persist")
	}

	// Simulate a restart by reconstructing the store from the same in-memory
	// contents (an empty-path store keeps its map across reads, mirroring what
	// a file-backed store reloads from disk).
	reloaded, err := store.New("")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	reg2 := state.New()
	m2 := metrics.New()
	a2 := audit.NewRegistry(reloaded)
	sy2 := sync.NewService(a2, reloaded, reg2, m2)

	// Copy persisted keys the way a file-backed store would on load.
	if v, ok := st.Get("sync:durable:A"); ok {
		_ = reloaded.Put("sync:durable:A", v)
	}

	if !sy2.Durable("A") {
		t.Fatalf("Durable must survive restart")
	}
}
