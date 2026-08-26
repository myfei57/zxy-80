package avr

func (svc *Service) Excited(id string) bool {
	raw, ok := svc.store.Get(excitedKey(id))
	return ok && raw == "true"
}

func (svc *Service) Summary(id string) map[string]string {
	return map[string]string{
		"excited": boolText(svc.Excited(id)),
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
