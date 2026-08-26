package gov

import (
	"genset/internal/audit"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
	"genset/internal/sync"
)

type Service struct {
	sync    *sync.Service
	audit   *audit.Registry
	store   *store.Store
	state   *state.Registry
	metrics *metrics.Registry
	book    *shareBook
}

func NewService(sy *sync.Service, a *audit.Registry, s *store.Store, st *state.Registry, m *metrics.Registry) *Service {
	return &Service{
		sync:    sy,
		audit:   a,
		store:   s,
		state:   st,
		metrics: m,
		book:    newShareBook(),
	}
}

func targetKey(id string) string {
	return "gov:target:" + id
}
