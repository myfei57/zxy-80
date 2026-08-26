package engine

import "errors"

func (m *Machine) Stop(id string) error {
	if !m.Running(id) {
		return errors.New("engine is not running")
	}
	if err := m.store.Put(statusKey(id), "stopped"); err != nil {
		return err
	}
	m.state.Set("engine", "status:"+id, "stopped")
	m.metrics.Inc("engine:stop")
	if _, err := m.audit.Record("engine:stop", id, "engine stopped"); err != nil {
		return err
	}
	return nil
}
