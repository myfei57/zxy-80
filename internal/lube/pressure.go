package lube

import (
	"strconv"
)

func (svc *Service) Establish(id string) error {
	if err := svc.store.Put(pressureKey(id), strconv.Itoa(PressureMinimum+50)); err != nil {
		return err
	}
	svc.state.Set("lube", "pressure:"+id, "true")
	if _, err := svc.audit.Record("lube:establish", id, "pressure established"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) Established(id string) bool {
	return svc.PressureValue(id) >= PressureMinimum
}

func (svc *Service) AssertEstablished(id string) error {
	value := svc.PressureValue(id)
	if value >= PressureMinimum {
		return nil
	}
	if err := svc.store.Put(deniedKey(id), "true"); err != nil {
		return err
	}
	if err := svc.store.Put(pressureKey(id), strconv.Itoa(value)); err != nil {
		return err
	}
	svc.state.Set("lube", "denied:"+id, "true")
	if _, err := svc.audit.Record("lube:deny-start", id, "pressure below minimum"); err != nil {
		return err
	}
	return ErrPressureNotEstablished
}

func (svc *Service) PressureValue(id string) int {
	raw, ok := svc.store.Get(pressureKey(id))
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}
