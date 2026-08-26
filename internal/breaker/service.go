package breaker

import (
	"genset/internal/audit"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/state"
	"genset/internal/store"
	"genset/internal/sync"
)

type Service struct {
	lube        *lube.Service
	sync        *sync.Service
	audit       *audit.Registry
	store       *store.Store
	state       *state.Registry
	metrics     *metrics.Registry
	busSnapshot map[string]bool
}

func NewService(l *lube.Service, sy *sync.Service, a *audit.Registry, s *store.Store, st *state.Registry, m *metrics.Registry) *Service {
	return &Service{lube: l, sync: sy, audit: a, store: s, state: st, metrics: m}
}

func closedKey(id string) string {
	return "breaker:closed:" + id
}

func tripKey(id string) string {
	return "breaker:trip:" + id
}

func interlockKey(id string) string {
	return "breaker:interlock:" + id
}

func loadReleaseKey(id string) string {
	return "breaker:load-release:" + id
}

func openSeqKey(id string) string {
	return "breaker:open-seq:" + id
}

func parallelReleaseKey(id string) string {
	return "breaker:parallel-release:" + id
}

func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("breaker:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("breaker", "denied:"+id, "true")
	svc.metrics.Inc("breaker:denied")
	if _, err := svc.audit.Record("breaker:deny", id, cause.Error()); err != nil {
		return err
	}
	return cause
}
