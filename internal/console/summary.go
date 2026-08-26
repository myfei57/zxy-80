package console

import "net/http"

func (s *Server) summary(w http.ResponseWriter, req *http.Request) {
	out := map[string]any{}
	for _, id := range s.ns.Units() {
		out[id] = s.control.UnitState(id)
	}
	out["events"] = s.state.Events()
	out["metrics"] = s.metrics.Snapshot()
	writeJSON(w, http.StatusOK, out)
}
