package sync

import (
	"strconv"
	"strings"
)

func (svc *Service) Persist(id string) error {
	phase := svc.PhaseFor(id)
	freq := svc.FreqHz(id)
	record := strings.Join([]string{
		"phase=" + strconv.Itoa(phase),
		"freq=" + strconv.FormatFloat(freq, 'f', 2, 64),
		"confirmed=true",
	}, ";")
	if err := svc.store.Put(durableKey(id), record); err != nil {
		return err
	}
	if err := svc.store.Put(phaseKey(id), strconv.Itoa(phase)); err != nil {
		return err
	}
	if err := svc.store.Put(freqKey(id), strconv.FormatFloat(freq, 'f', 2, 64)); err != nil {
		return err
	}
	svc.state.Set("sync", "durable:"+id, "true")
	svc.metrics.Inc("sync:persist")
	if _, err := svc.audit.Record("sync:persist", id, "sync state durable"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) Durable(id string) bool {
	raw, ok := svc.store.Get(durableKey(id))
	if !ok {
		return false
	}
	return len(raw) > 0
}
