package breaker

func (svc *Service) LoadAdjustReady(id string) error {
	if !svc.Closed(id) {
		return svc.deny(id, ErrBreakerNotClosed)
	}
	if err := svc.store.Put(loadReleaseKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("breaker", "load-gate:"+id, "true")
	svc.metrics.Inc("breaker:load-gate")
	if _, err := svc.audit.Record("breaker:load-gate", id, "load adjust released"); err != nil {
		return err
	}
	return nil
}
