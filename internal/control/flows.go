package control

import (
	"fmt"
)

func (r *Runner) Parallel(id string) error {
	if !r.ns.Contains(id) {
		return fmt.Errorf("unit %s is not registered", id)
	}
	if err := r.lube.Establish(id); err != nil {
		return err
	}
	r.state.AddEvent("parallel", "unit "+id+" establishing")
	if err := r.engine.Start(id); err != nil {
		return err
	}
	r.state.AddEvent("parallel", "unit "+id+" started")
	if err := r.sync.Persist(id); err != nil {
		return err
	}
	// 同期联锁：先确认频率差并落盘，再放行合闸与调速。
	// 调速器要求频率差确认，未确认前禁止调速，否则并车失败、断路器反复合分。
	if err := r.sync.CheckFreq(id); err != nil {
		return err
	}
	if !r.sync.FreqConfirmed(id) {
		return fmt.Errorf("unit %s frequency difference not confirmed", id)
	}
	r.sync.BusReady(id, true)
	if err := r.breaker.Close(id); err != nil {
		return err
	}
	if err := r.gov.Adjust(id); err != nil {
		return err
	}
	if err := r.load.Adjust(id); err != nil {
		return err
	}
	if err := r.avr.Excite(id); err != nil {
		return err
	}
	r.state.Set("control", "parallel:"+id, "true")
	r.metrics.Inc("control:parallel")
	r.state.AddEvent("parallel", "unit "+id+" paralleled")
	if _, err := r.audit.Record("control:parallel", id, "unit paralleled"); err != nil {
		return err
	}
	return nil
}

func (r *Runner) Stop(id string) error {
	if !r.ns.Contains(id) {
		return fmt.Errorf("unit %s is not registered", id)
	}
	if err := r.breaker.Open(id); err != nil {
		return err
	}
	r.state.AddEvent("stop", "unit "+id+" breaker opened")
	if err := r.avr.Deexcite(id); err != nil {
		return err
	}
	if err := r.engine.Stop(id); err != nil {
		return err
	}
	r.sync.BusReady(id, false)
	r.state.Set("control", "parallel:"+id, "false")
	r.metrics.Inc("control:stop")
	r.state.AddEvent("stop", "unit "+id+" stopped")
	if _, err := r.audit.Record("control:stop", id, "unit stopped"); err != nil {
		return err
	}
	return nil
}

func (r *Runner) HotRestart(id string) error {
	if !r.ns.Contains(id) {
		return fmt.Errorf("unit %s is not registered", id)
	}
	r.state.AddEvent("hot-restart", "unit "+id+" hot restart requested")
	return r.engine.HotRestart(id)
}

func (r *Runner) ParallelAll() map[string]error {
	results := map[string]error{}
	for _, id := range r.ns.Units() {
		results[id] = r.Parallel(id)
	}
	return results
}

func (r *Runner) StopAll() map[string]error {
	results := map[string]error{}
	for _, id := range r.ns.Units() {
		results[id] = r.Stop(id)
	}
	return results
}

func (r *Runner) Reset(id string) error {
	if !r.ns.Contains(id) {
		return fmt.Errorf("unit %s is not registered", id)
	}
	keys := []string{
		"engine:denied:" + id,
		"breaker:denied:" + id,
		"load:denied:" + id,
		"gov:denied:" + id,
		"avr:denied:" + id,
		"sync:durable:" + id,
		"sync:freq-confirmed:" + id,
		"breaker:closed:" + id,
		"lube:latch:" + id,
		"lube:alarm:" + id,
	}
	for _, key := range keys {
		if err := r.store.Delete(key); err != nil {
			return err
		}
	}
	r.sync.BusClear()
	r.load.ResetShares()
	r.gov.ResetShares()
	r.state.Set("control", "reset:"+id, "true")
	r.metrics.Inc("control:reset")
	r.state.AddEvent("reset", "unit "+id+" reset")
	if _, err := r.audit.Record("control:reset", id, "unit reset"); err != nil {
		return err
	}
	return nil
}

func (r *Runner) UnitState(id string) map[string]any {
	return map[string]any{
		"lube":        r.lube.Summary(id),
		"engine":      r.engine.Summary(id),
		"sync":        r.sync.Summary(id),
		"breaker":     r.breaker.Summary(id),
		"gov":         r.gov.Summary(id),
		"load":        r.load.Summary(id),
		"avr":         r.avr.Summary(id),
		"fuel_level":  r.fuel.Level(id),
		"bus_version": r.sync.BusVersion(),
	}
}
