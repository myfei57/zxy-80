package breaker

func (svc *Service) Trip(id string) error {
	if err := svc.store.Put(tripKey(id), "true"); err != nil {
		return err
	}
	if err := svc.store.Put(interlockKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("breaker", "trip:"+id, "true")
	svc.metrics.Inc("breaker:trip")
	if _, err := svc.audit.Record("breaker:trip", id, "breaker tripped"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) ClearTrip(id string) error {
	if err := svc.store.Delete(tripKey(id)); err != nil {
		return err
	}
	if err := svc.store.Delete(interlockKey(id)); err != nil {
		return err
	}
	if err := svc.sync.Release(id); err != nil {
		return err
	}
	svc.state.Set("breaker", "trip:"+id, "false")
	svc.metrics.Inc("breaker:clear-trip")
	if _, err := svc.audit.Record("breaker:trip-clear", id, "trip cleared"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) CanClose(id string) bool {
	_, interlock := svc.store.Get(interlockKey(id))
	return !interlock
}

// syncDurable reports whether the synchronizer's state for the unit has been
// persisted. Closing before the phase baseline is durable risks an out-of-
// phase close after a restart, so Close enforces this as a hard gate.
func (svc *Service) syncDurable(id string) bool {
	return svc.sync.Durable(id)
}
