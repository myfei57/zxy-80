package sync

import "strconv"

func (svc *Service) BusReady(id string, ready bool) {
	svc.bus.setReady(id, ready)
}

func (svc *Service) BusAllReady(ids []string) bool {
	return svc.bus.allReady(ids)
}

func (svc *Service) BusVersion() int64 {
	return svc.bus.version()
}

func (svc *Service) BusSnapshot() map[string]bool {
	return svc.bus.snapshot()
}

func (svc *Service) BusClear() {
	svc.bus.clear()
}

func (svc *Service) Released(id string) bool {
	raw, ok := svc.store.Get(releaseKey(id))
	return ok && raw == "true"
}

func (svc *Service) Summary(id string) map[string]string {
	return map[string]string{
		"durable":      boolText(svc.Durable(id)),
		"freq":         strconv.FormatFloat(svc.FreqHz(id), 'f', 2, 64),
		"freq_confirmed": boolText(svc.FreqConfirmed(id)),
		"phase":        strconv.Itoa(svc.PhaseFor(id)),
		"bus_ready":    boolText(svc.BusAllReady([]string{id})),
		"released":     boolText(svc.Released(id)),
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
