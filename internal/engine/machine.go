package engine

import (
	"genset/internal/audit"
	"genset/internal/fuel"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
)

type Machine struct {
	lube    *lube.Service
	fuel    *fuel.Service
	audit   *audit.Registry
	store   *store.Store
	state   *state.Registry
	metrics *metrics.Registry
}

func NewMachine(l *lube.Service, f *fuel.Service, a *audit.Registry, s *store.Store, st *state.Registry, m *metrics.Registry) *Machine {
	return &Machine{lube: l, fuel: f, audit: a, store: s, state: st, metrics: m}
}

func statusKey(id string) string {
	return "engine:status:" + id
}
