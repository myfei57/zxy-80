package load

import (
	"strconv"
)

func (svc *Service) Adjust(id string) error {
	return svc.commitLoad(id)
}

func (svc *Service) ReParallel(id string) error {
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
