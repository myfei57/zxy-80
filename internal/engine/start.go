package engine

import (
	"fmt"
)

func (m *Machine) Start(id string) error {
	if err := m.lube.AssertEstablished(id); err != nil {
		return m.deny(id, err)
	}
	m.gateOK(id)
	if err := m.fuel.Prime(id); err != nil {
		return m.deny(id, err)
	}
	return m.Crank(id)
}

func (m *Machine) HotRestart(id string) error {
	if err := m.lube.AssertEstablished(id); err != nil {
		return m.deny(id, err)
	}
	m.gateOK(id)
	if err := m.fuel.Prime(id); err != nil {
		return m.deny(id, err)
	}
	return m.Crank(id)
}

func (m *Machine) gateOK(id string) {
	m.state.Set("engine", "gate:lube:"+id, "true")
	m.metrics.Inc("engine:lube-gate")
}

func (m *Machine) deny(id string, cause error) error {
	if err := m.store.Put("engine:denied:"+id, "true"); err != nil {
		return err
	}
	m.state.Set("engine", "denied:"+id, "true")
	m.metrics.Inc("engine:denied")
	if _, err := m.audit.Record("engine:deny", id, cause.Error()); err != nil {
		return err
	}
	return fmt.Errorf("engine start denied: %w", cause)
}
