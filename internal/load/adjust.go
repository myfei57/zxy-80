package load

import (
	"fmt"
	"strconv"
)

func (svc *Service) Adjust(id string) error {
	return svc.commitLoad(id)
}

func (svc *Service) ReParallel(id string) error {
	return svc.commitLoad(id)
}

func (svc *Service) commitLoad(id string) error {
	// 负荷调节必须在断路器合闸之后进行：机组未并网就推负荷会被拖成逆功率，
	// 触发逆功率保护跳闸，因此断路器未合闸时一律拒绝调负荷。
	if !svc.breaker.Closed(id) {
		return svc.deny(id, ErrBreakerNotClosed)
	}
	next := svc.kw(id) + 10
	if err := svc.store.Put(loadKey(id), strconv.Itoa(next)); err != nil {
		return err
	}
	svc.ApplyShare(id, float64(next))
	svc.state.Set("load", "kw:"+id, strconv.Itoa(next))
	svc.metrics.Inc("load:adjust")
	if _, err := svc.audit.Record("load:adjust", id, "load adjusted"); err != nil {
		return err
	}
	return nil
}

// deny records a rejected load adjustment so it surfaces in state/metrics/audit
// alongside the other subsystems' denial paths.
func (svc *Service) deny(id string, cause error) error {
	if err := svc.store.Put("load:denied:"+id, "true"); err != nil {
		return err
	}
	svc.state.Set("load", "denied:"+id, "true")
	svc.metrics.Inc("load:denied")
	if _, err := svc.audit.Record("load:deny", id, cause.Error()); err != nil {
		return err
	}
	return fmt.Errorf("load denied: %w", cause)
}
