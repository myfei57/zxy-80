package breaker

func (svc *Service) ParallelBlocked(id string) bool {
	return svc.lube.Latched(id)
}

func (svc *Service) ParallelRelease(id string) error {
	if svc.lube.AlarmActive(id) {
		return svc.deny(id, ErrLubeLatch)
	}
	return nil
}
