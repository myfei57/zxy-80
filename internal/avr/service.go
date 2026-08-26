package avr

import (
	"genset/internal/audit"
	"genset/internal/breaker"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
)

type Service struct {
	breakers *breaker.Service
	audit    *audit.Registry
	store    *store.Store
	state    *state.Registry
	metrics  *metrics.Registry
}

func NewService(b *breaker.Service, a *audit.Registry, s *store.Store, st *state.Registry, m *metrics.Registry) *Service {
	return &Service{breakers: b, audit: a, store: s, state: st, metrics: m}
}

func excitedKey(id string) string {
	return "avr:excited:" + id
}
