package fuel

import (
	"genset/internal/state"
	"genset/internal/store"
)

type Service struct {
	store *store.Store
	state *state.Registry
}

func NewService(s *store.Store, st *state.Registry) *Service {
	return &Service{store: s, state: st}
}

func levelKey(id string) string {
	return "fuel:level:" + id
}
