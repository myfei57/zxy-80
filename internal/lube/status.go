package lube

import "strconv"

func (svc *Service) Summary(id string) map[string]string {
	return map[string]string{
		"pressure_kpa": strconv.Itoa(svc.PressureValue(id)),
		"established":  boolText(svc.Established(id)),
		"latched":      boolText(svc.Latched(id)),
		"alarm":        boolText(svc.AlarmActive(id)),
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
