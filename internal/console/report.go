package console

import (
	"net/http"

	"genset/internal/planner"
)

func (s *Server) report(w http.ResponseWriter, req *http.Request) {
	states := map[string]map[string]any{}
	for _, id := range s.ns.Units() {
		states[id] = s.control.UnitState(id)
	}
	plan := planner.Build(s.ns.Units(), func(id string) map[string]any {
		return states[id]
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"plan":    plan,
		"summary": planner.Summary(plan),
	})
}
