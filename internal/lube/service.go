package lube

import (
	"genset/internal/audit"
	"genset/internal/state"
	"genset/internal/store"
)

type Service struct {
	audit *audit.Registry
	store *store.Store
	state *state.Registry
}

func NewService(a *audit.Registry, s *store.Store, st *state.Registry) *Service {
	return &Service{audit: a, store: s, state: st}
}

func pressureKey(id string) string {
	return "lube:pressure:" + id
}

func latchKey(id string) string {
	return "lube:latch:" + id
}

func alarmKey(id string) string {
	return "lube:alarm:" + id
}

func deniedKey(id string) string {
	return "lube:denied:" + id
}

func clearSeqKey(id string) string {
	return "lube:clear-seq:" + id
}
