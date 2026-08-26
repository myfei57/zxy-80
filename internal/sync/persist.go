package sync

func (svc *Service) Persist(id string) error {
	svc.state.Set("sync", "durable:"+id, "true")
	return nil
}

func (svc *Service) Durable(id string) bool {
	raw, ok := svc.store.Get(durableKey(id))
	if !ok {
		return false
	}
	return len(raw) > 0
}
