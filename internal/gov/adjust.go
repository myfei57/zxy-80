package gov

import "fmt"

// Adjust 推动调速器按目标频率动作。
// 联锁：频率差必须经 sync.CheckFreq 确认并落盘，否则禁止调速。
func (svc *Service) Adjust(id string) error {
	if err := svc.requireFreqConfirmed(id); err != nil {
		return err
	}
	return svc.commitAdjust(id)
}

// Retry 复盘重试调速，同样必须满足频率差确认联锁。
func (svc *Service) Retry(id string) error {
	if err := svc.requireFreqConfirmed(id); err != nil {
		return err
	}
	return svc.commitAdjust(id)
}

// requireFreqConfirmed 是调速前置闸门：未确认则拒绝并落审计，
// 不写入 target，保证调速器在频率差建立前不动。
func (svc *Service) requireFreqConfirmed(id string) error {
	if svc.sync.FreqConfirmed(id) {
		return nil
	}
	return svc.deny(id, ErrFreqNotConfirmed)
}

func (svc *Service) commitAdjust(id string) error {
	if err := svc.store.Put(targetKey(id), formatHz(svc.Target(id))); err != nil {
		return err
	}
	svc.state.Set("gov", "adjusted:"+id, "true")
	svc.metrics.Inc("gov:adjust")
	if _, err := svc.audit.Record("gov:adjust", id, "governor adjusted"); err != nil {
		return err
	}
	return nil
}

// deny 记录调速被拒事件并返回原因，与其他子系统的 deny 语义保持一致。
func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("gov:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("gov", "denied:"+id, "true")
	svc.metrics.Inc("gov:denied")
	if _, err := svc.audit.Record("gov:deny", id, cause.Error()); err != nil {
		return err
	}
	return fmt.Errorf("governor adjust denied: %w", cause)
}
