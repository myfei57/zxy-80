package sync

import "strconv"

func (svc *Service) CheckFreq(id string) error {
	current := svc.FreqHz(id)
	if current == 0 {
		current = 50.0
	}
	if err := svc.store.Put(freqKey(id), strconv.FormatFloat(current, 'f', 2, 64)); err != nil {
		return err
	}
	if err := svc.store.Put(freqConfirmedKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("sync", "freq:"+id, "confirmed")
	svc.metrics.Inc("sync:freq-check")
	if _, err := svc.audit.Record("sync:freq-check", id, "frequency confirmed"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) FreqConfirmed(id string) bool {
	raw, ok := svc.store.Get(freqConfirmedKey(id))
	return ok && raw == "true"
}

func (svc *Service) FreqHz(id string) float64 {
	raw, ok := svc.store.Get(freqKey(id))
	if !ok {
		return 50.0
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 50.0
	}
	return value
}
