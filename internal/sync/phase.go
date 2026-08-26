package sync

import "strconv"

func (svc *Service) Recalibrate(id string, degrees int) error {
	normalized := ((degrees % 360) + 360) % 360
	if err := svc.store.Put(phaseKey(id), strconv.Itoa(normalized)); err != nil {
		return err
	}
	svc.phase[id] = normalized
	svc.state.Set("sync", "phase:"+id, strconv.Itoa(normalized))
	svc.metrics.Inc("sync:recalibrate")
	seq := svc.RecalibrationSeq(id) + 1
	if err := svc.store.Put("sync:recal-seq:"+id, strconv.Itoa(seq)); err != nil {
		return err
	}
	svc.state.Set("sync", "recal-seq:"+id, strconv.Itoa(seq))
	if _, err := svc.audit.Record("sync:recalibrate", id, "phase baseline updated"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) RecalibrationSeq(id string) int {
	raw, ok := svc.store.Get("sync:recal-seq:" + id)
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func (svc *Service) PhaseFor(id string) int {
	raw, ok := svc.store.Get(phaseKey(id))
	if !ok {
		return svc.phase[id]
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return svc.phase[id]
	}
	return value
}
