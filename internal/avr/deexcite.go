package avr

import "errors"

var ErrBreakerStillClosed = errors.New("breaker still closed")

func (svc *Service) Deexcite(id string) error {
	if svc.breakers.Closed(id) {
		return svc.deny(id, ErrBreakerStillClosed)
	}
	return svc.setExcited(id, false)
}

func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("avr:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("avr", "denied:"+id, "true")
	if _, err := svc.audit.Record("avr:deny", id, cause.Error()); err != nil {
		return err
	}
	return cause
}
