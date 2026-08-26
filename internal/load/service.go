package load

import (
	"genset/internal/audit"
	"genset/internal/breaker"
	"genset/internal/gov"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
)

type Service struct {
	breaker *breaker.Service
	gov     *gov.Service
	audit   *audit.Registry
	store   *store.Store
	state   *state.Registry
	metrics *metrics.Registry
	book    *shareBook
}

func NewService(b *breaker.Service, g *gov.Service, a *audit.Registry, s *store.Store, st *state.Registry, m *metrics.Registry) *Service {
	return &Service{
		breaker: b,
		gov:     g,
		audit:   a,
		store:   s,
		state:   st,
		metrics: m,
		book:    newShareBook(),
	}
}

func loadKey(id string) string {
	return "load:kw:" + id
}

func tripKey(id string) string {
	return "load:trip:" + id
}
