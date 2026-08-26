package avr

func (svc *Service) Excite(id string) error {
	return svc.setExcited(id, true)
}

func (svc *Service) setExcited(id string, value bool) error {
	text := "false"
	if value {
		text = "true"
	}
	if err := svc.store.Put(excitedKey(id), text); err != nil {
		return err
	}
	svc.state.Set("avr", "excited:"+id, text)
	svc.metrics.Inc("avr:excite-change")
	if _, err := svc.audit.Record("avr:excite", id, "excitation updated"); err != nil {
		return err
	}
	return nil
}
