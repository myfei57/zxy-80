package lube

func (svc *Service) SetAlarm(id string) error {
	if err := svc.store.Put(latchKey(id), "true"); err != nil {
		return err
	}
	if err := svc.store.Put(alarmKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("lube", "alarm:"+id, "true")
	if _, err := svc.audit.Record("lube:alarm", id, "pressure alarm latched"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) ClearAlarm(id string) error {
	if err := svc.store.Delete(alarmKey(id)); err != nil {
		return err
	}
	if _, err := svc.audit.Record("lube:alarm-clear", id, "pressure alarm cleared"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) Latched(id string) bool {
	_, ok := svc.store.Get(latchKey(id))
	return ok
}

func (svc *Service) AlarmActive(id string) bool {
	_, ok := svc.store.Get(alarmKey(id))
	return ok
}
