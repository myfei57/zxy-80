package sync

import "strconv"

func (svc *Service) CheckFreq(id string) error {
	svc.state.Set("sync", "freq:"+id, "confirmed")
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
