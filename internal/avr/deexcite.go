package avr

func (svc *Service) Deexcite(id string) error {
	// De-excitation must not run while the breaker is still closed: dropping
	// field excitation while the unit remains tied to the bus leaves the
	// generator carrying load in an unexcited state, which drives abnormal
	// stator current. The breaker must open first; the interlock is enforced
	// here so it holds for both the stop sequence and direct API calls.
	if svc.breakers.Closed(id) {
		return svc.deny(id, ErrBreakerStillClosed)
	}
	return svc.setExcited(id, false)
}
