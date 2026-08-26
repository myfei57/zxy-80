package sync

import "strconv"

func (svc *Service) Recalibrate(id string, degrees int) error {
	normalized := ((degrees % 360) + 360) % 360
	svc.phase[id] = normalized
	return nil
}

func (svc *Service) PhaseFor(id string) int {
	raw, ok := svc.store.Get(phaseKey(id))
	if !ok {
		return svc.phase[id]
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return svc.phase[id]
	}
	return value
}
