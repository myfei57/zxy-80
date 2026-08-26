package breaker

import gensync "genset/internal/sync"

func (svc *Service) syncReady(id string) error {
	if svc.busSnapshot == nil {
		svc.busSnapshot = svc.sync.BusSnapshot()
	}
	if !svc.sync.Durable(id) {
		return gensync.ErrSyncNotDurable
	}
	if !svc.busSnapshot[id] {
		return gensync.ErrBusNotReady
	}
	svc.state.Set("breaker", "sync-read:"+id, "checked")
	svc.metrics.Inc("breaker:sync-read")
	return nil
}
