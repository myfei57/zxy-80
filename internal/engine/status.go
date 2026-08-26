package engine

func (m *Machine) Running(id string) bool {
	return m.Status(id) == "running"
}

func (m *Machine) Status(id string) string {
	raw, ok := m.store.Get(statusKey(id))
	if !ok {
		return "idle"
	}
	return raw
}

func (m *Machine) denied(id string) bool {
	_, ok := m.store.Get("engine:denied:" + id)
	return ok
}

func (m *Machine) Summary(id string) map[string]string {
	return map[string]string{
		"status": m.Status(id),
		"denied": boolText(m.denied(id)),
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
