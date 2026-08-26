package gov

import "strconv"

func (svc *Service) Summary(id string) map[string]string {
	adjusted, _ := svc.state.Get("gov", "adjusted:"+id)
	if adjusted == "" {
		adjusted = "false"
	}
	return map[string]string{
		"target":      formatHz(svc.Target(id)),
		"adjusted":    adjusted,
		"share":       strconv.FormatFloat(svc.ShareOf(id), 'f', 2, 64),
		"share_count": strconv.Itoa(svc.ShareCount()),
	}
}
