package engine

func (m *Machine) Crank(id string) error {
	if err := m.store.Put(statusKey(id), "running"); err != nil {
		return err
	}
	m.state.Set("engine", "status:"+id, "running")
	m.metrics.Inc("engine:start")
	if _, err := m.audit.Record("engine:start", id, "engine running"); err != nil {
		return err
	}
	return nil
}
