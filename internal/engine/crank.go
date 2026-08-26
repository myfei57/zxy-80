package engine

func (m *Machine) Crank(id string) error {
	// Lubricating oil pressure must be established before the bearings are
	// spun. Cranking with no oil film lets the journal run dry for the first
	// few seconds, raising head noise and wearing the bearing shells faster
	// than normal. Refuse to crank until pressure is confirmed built up.
	if !m.lube.Established(id) {
		return m.deny(id, ErrLubeNotEstablished)
	}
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
