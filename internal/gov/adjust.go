package gov

import "fmt"

func (svc *Service) Adjust(id string) error {
	if !svc.sync.FreqConfirmed(id) {
		return svc.deny(id, ErrFreqNotConfirmed)
	}
	return svc.commitAdjust(id)
}

func (svc *Service) Retry(id string) error {
	if !svc.sync.FreqConfirmed(id) {
		return svc.deny(id, ErrFreqNotConfirmed)
	}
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

func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("gov:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("gov", "denied:"+id, "true")
	if _, err := svc.audit.Record("gov:deny", id, cause.Error()); err != nil {
		return err
	}
	return fmt.Errorf("governor denied: %w", cause)
}
