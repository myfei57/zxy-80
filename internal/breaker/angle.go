package breaker

func (svc *Service) Angle(id string, phaseDeg int) int {
	base := svc.sync.PhaseFor(id)
	return ((phaseDeg - base) % 360 + 360) % 360
}
