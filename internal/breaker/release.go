package breaker

func (svc *Service) ParallelBlocked(id string) bool {
	return svc.lube.Latched(id)
}

func (svc *Service) ParallelRelease(id string) error {
	if svc.lube.Latched(id) {
		return svc.deny(id, ErrLubeLatch)
	}
	if err := svc.store.Put(parallelReleaseKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("breaker", "parallel-release:"+id, "true")
	svc.metrics.Inc("breaker:parallel-release")
	if _, err := svc.audit.Record("breaker:parallel-release", id, "parallel release armed"); err != nil {
		return err
	}
	return nil
}
