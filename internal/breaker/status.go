package breaker

import "strconv"

func (svc *Service) Closed(id string) bool {
	_, ok := svc.store.Get(closedKey(id))
	return ok
}

func (svc *Service) Summary(id string) map[string]string {
	return map[string]string{
		"closed":            boolText(svc.Closed(id)),
		"can_close":         boolText(svc.CanClose(id)),
		"parallel_blocked":  boolText(svc.ParallelBlocked(id)),
		"sync_durable":      boolText(svc.syncDurable(id)),
		"open_seq":          strconv.Itoa(svc.OpenSeq(id)),
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
