package sync

func (svc *Service) Persist(id string) error {
	if err := svc.store.Put(durableKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("sync", "durable:"+id, "true")
	svc.metrics.Inc("sync:persist")
	if _, err := svc.audit.Record("sync:persist", id, "sync state persisted"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) Durable(id string) bool {
	raw, ok := svc.store.Get(durableKey(id))
	if !ok {
		return false
	}
	return len(raw) > 0
}
