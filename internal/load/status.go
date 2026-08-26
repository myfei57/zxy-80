package load

import "strconv"

func (svc *Service) kw(id string) int {
	raw, ok := svc.store.Get(loadKey(id))
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func (svc *Service) Summary(id string) map[string]string {
	return map[string]string{
		"kw":      strconv.Itoa(svc.kw(id)),
		"tripped": boolText(svc.Tripped(id)),
		"share":   strconv.FormatFloat(svc.ShareOf(id), 'f', 2, 64),
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
