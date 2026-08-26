package avr

func (svc *Service) Deexcite(id string) error {
	return svc.setExcited(id, false)
}
