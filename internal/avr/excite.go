package avr

import "fmt"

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

// deny records the rejection in the persistent and in-memory state and returns
// the cause wrapped in an avr-scoped error. It mirrors the deny helpers used
// by the breaker, governor, and load services so that a denied transition is
// observable through the same audit/state surfaces as a successful one.
func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("avr:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("avr", "denied:"+id, "true")
	if _, err := svc.audit.Record("avr:deny", id, cause.Error()); err != nil {
		return err
	}
	return fmt.Errorf("de-excitation denied: %w", cause)
}
