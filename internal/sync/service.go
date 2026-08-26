package sync

import (
	"genset/internal/audit"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
)

type Service struct {
	audit   *audit.Registry
	store   *store.Store
	state   *state.Registry
	metrics *metrics.Registry
	bus     *bus
	phase   map[string]int
}

func NewService(a *audit.Registry, s *store.Store, st *state.Registry, m *metrics.Registry) *Service {
	return &Service{
		audit:   a,
		store:   s,
		state:   st,
		metrics: m,
		bus:     newBus(),
		phase:   map[string]int{},
	}
}

func durableKey(id string) string {
	return "sync:durable:" + id
}

func phaseKey(id string) string {
	return "sync:phase:" + id
}

func freqKey(id string) string {
	return "sync:freq:" + id
}

func freqConfirmedKey(id string) string {
	return "sync:freq-confirmed:" + id
}

func releaseKey(id string) string {
	return "sync:release:" + id
}
