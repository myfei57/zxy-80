package gov

func (svc *Service) Adjust(id string) error {
	return svc.commitAdjust(id)
}

func (svc *Service) Retry(id string) error {
	return svc.commitAdjust(id)
}

func (svc *Service) commitAdjust(id string) error {
	if err := svc.store.Put(targetKey(id), formatHz(svc.Target(id))); err != nil {
		return err
	}
	svc.state.Set("gov", "adjusted:"+id, "true")
	svc.metrics.Inc("gov:adjust")
	if _, err := svc.audit.Record("gov:adjust", id, "governor adjusted"); err != nil {
		return err
	}
	return nil
}
