package sync

import "strconv"

func (svc *Service) Release(id string) error {
	if err := svc.store.Put(releaseKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("sync", "release:"+id, "true")
	svc.metrics.Inc("sync:release")
	if _, err := svc.audit.Record("sync:release", id, "close release confirmed"); err != nil {
		return err
	}
	if err := svc.store.Put("sync:release-seq:"+id, strconv.Itoa(svc.ReleaseSeq(id)+1)); err != nil {
		return err
	}
	return nil
}

func (svc *Service) ReleaseSeq(id string) int {
	raw, ok := svc.store.Get("sync:release-seq:" + id)
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}
