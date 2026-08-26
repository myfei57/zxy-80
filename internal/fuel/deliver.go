package fuel

import (
	"errors"
	"strconv"
)

func (svc *Service) Prime(id string) error {
	level := svc.Level(id)
	if level <= 0 {
		return errors.New("fuel tank is empty")
	}
	return svc.Consume(id, 1)
}

func (svc *Service) Consume(id string, liters int) error {
	if liters <= 0 {
		return errors.New("consumption must be positive")
	}
	level := svc.Level(id)
	if level < liters {
		return errors.New("insufficient fuel")
	}
	if err := svc.store.Put(levelKey(id), strconv.Itoa(level-liters)); err != nil {
		return err
	}
	svc.state.Set("fuel", id, strconv.Itoa(level-liters))
	return nil
}
