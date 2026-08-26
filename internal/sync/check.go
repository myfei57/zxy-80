package sync

import "strconv"

// CheckFreq 确认机组频率差满足同期条件。
// 频率差确认是调速与合闸的前置联锁：必须先落盘确认标志，
// 后续 FreqConfirmed 才能据此放行调速器动作，避免未确认前调速。
func (svc *Service) CheckFreq(id string) error {
	if err := svc.store.Put(freqConfirmedKey(id), "true"); err != nil {
		return err
	}
	svc.state.Set("sync", "freq:"+id, "confirmed")
	svc.state.Set("sync", "freq-confirmed:"+id, "true")
	svc.metrics.Inc("sync:check-freq")
	if _, err := svc.audit.Record("sync:check-freq", id, "frequency difference confirmed"); err != nil {
		return err
	}
	return nil
}

func (svc *Service) FreqConfirmed(id string) bool {
	raw, ok := svc.store.Get(freqConfirmedKey(id))
	return ok && raw == "true"
}

// ClearFreq 撤销频率差确认，供复位/解列时恢复联锁初态使用。
func (svc *Service) ClearFreq(id string) error {
	if err := svc.store.Delete(freqConfirmedKey(id)); err != nil {
		return err
	}
	svc.state.Set("sync", "freq:"+id, "")
	svc.state.Set("sync", "freq-confirmed:"+id, "false")
	return nil
}

func (svc *Service) FreqHz(id string) float64 {
	raw, ok := svc.store.Get(freqKey(id))
	if !ok {
		return 50.0
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 50.0
	}
	return value
}
