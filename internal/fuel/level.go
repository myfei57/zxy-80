package fuel

import (
	"errors"
	"strconv"
)

func (svc *Service) Refuel(id string, liters int) error {
	if liters <= 0 {
		return errors.New("refuel amount must be positive")
	}
	level := svc.Level(id)
	next := level + liters
	if err := svc.store.Put(levelKey(id), strconv.Itoa(next)); err != nil {
		return err
	}
	svc.state.Set("fuel", id, strconv.Itoa(next))
	return nil
}

func (svc *Service) Level(id string) int {
	raw, ok := svc.store.Get(levelKey(id))
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}
