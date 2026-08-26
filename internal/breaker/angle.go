package breaker

var phaseCache = map[string]int{}

func (svc *Service) Angle(id string, phaseDeg int) int {
	base, ok := phaseCache[id]
	if !ok {
		base = svc.sync.PhaseFor(id)
		phaseCache[id] = base
	}
	return ((phaseDeg - base) % 360 + 360) % 360
}
