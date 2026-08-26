package breaker

func (svc *Service) Close(id string) error {
	if !svc.CanClose(id) {
		return svc.deny(id, ErrCloseInterlock)
	}
	if !svc.syncDurable(id) {
		return svc.deny(id, ErrSyncNotDurable)
	}
	if err := svc.ParallelRelease(id); err != nil {
		return err
	}
	return svc.commitClose(id)
}

func (svc *Service) commitClose(id string) error {
	if err := svc.store.Put(closedKey(id), "true"); err != nil {
		return err
	}
	if err := svc.store.Put(loadReleaseKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("breaker", "closed:"+id, "true")
	svc.metrics.Inc("breaker:close")
	if _, err := svc.audit.Record("breaker:close", id, "breaker closed"); err != nil {
		return err
	}
	return nil
}
