package lube

import "strconv"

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
	if err := svc.store.Delete(latchKey(id)); err != nil {
		return err
	}
	if err := svc.store.Delete(alarmKey(id)); err != nil {
		return err
	}
	seq := svc.ClearSeq(id) + 1
	if err := svc.store.Put(clearSeqKey(id), strconv.Itoa(seq)); err != nil {
		return err
	}
	svc.state.Set("lube", "alarm:"+id, "false")
	svc.state.Set("lube", "clear-seq:"+id, strconv.Itoa(seq))
	if _, err := svc.audit.Record("lube:alarm-clear", id, "pressure alarm cleared"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) ClearSeq(id string) int {
	raw, ok := svc.store.Get(clearSeqKey(id))
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func (svc *Service) Latched(id string) bool {
	_, ok := svc.store.Get(latchKey(id))
	return ok
}

func (svc *Service) AlarmActive(id string) bool {
	_, ok := svc.store.Get(alarmKey(id))
	return ok
}
