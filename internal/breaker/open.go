package breaker

import "strconv"

func (svc *Service) Open(id string) error {
	if err := svc.store.Delete(closedKey(id)); err != nil {
		return err
	}
	if err := svc.store.Delete(loadReleaseKey(id)); err != nil {
		return err
	}
	seq := svc.OpenSeq(id) + 1
	if err := svc.store.Put(openSeqKey(id), strconv.Itoa(seq)); err != nil {
		return err
	}
	svc.state.Set("breaker", "closed:"+id, "false")
	svc.state.Set("breaker", "open-seq:"+id, strconv.Itoa(seq))
	svc.metrics.Inc("breaker:open")
	if _, err := svc.audit.Record("breaker:open", id, "breaker opened"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) OpenSeq(id string) int {
	raw, ok := svc.store.Get(openSeqKey(id))
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}
