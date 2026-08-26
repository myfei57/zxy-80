package load

func (svc *Service) ReverseTrip(id string) error {
	if err := svc.store.Put(tripKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("load", "trip:"+id, "true")
	svc.metrics.Inc("load:reverse-trip")
	if _, err := svc.audit.Record("load:reverse-trip", id, "reverse power tripped"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) Tripped(id string) bool {
	_, ok := svc.store.Get(tripKey(id))
	return ok
}
