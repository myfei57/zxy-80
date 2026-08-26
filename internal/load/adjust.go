package load

import (
	"fmt"
	"strconv"
)

func (svc *Service) Adjust(id string) error {
	if err := svc.breaker.LoadAdjustReady(id); err != nil {
		return svc.deny(id, err)
	}
	return svc.commitLoad(id)
}

func (svc *Service) ReParallel(id string) error {
	if err := svc.breaker.LoadAdjustReady(id); err != nil {
		return svc.deny(id, err)
	}
	return svc.commitLoad(id)
}

func (svc *Service) commitLoad(id string) error {
	next := svc.kw(id) + 10
	if err := svc.store.Put(loadKey(id), strconv.Itoa(next)); err != nil {
		return err
	}
	svc.ApplyShare(id, float64(next))
	svc.state.Set("load", "kw:"+id, strconv.Itoa(next))
	svc.metrics.Inc("load:adjust")
	if _, err := svc.audit.Record("load:adjust", id, "load adjusted"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("load:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("load", "denied:"+id, "true")
	if _, err := svc.audit.Record("load:deny", id, cause.Error()); err != nil {
		return err
	}
	return fmt.Errorf("load adjust denied: %w", cause)
}
