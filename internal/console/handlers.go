package console

import (
	"encoding/json"
	"net/http"
)

func decodeJSON(w http.ResponseWriter, req *http.Request, dst any) bool {
	if err := json.NewDecoder(req.Body).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) listUnits(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"units": s.ns.Units(),
		"count": s.ns.Count(),
	})
}

func (s *Server) stateView(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"state":    s.state.Snapshot(),
		"events":   s.state.Events(),
		"sequence": s.state.Sequence(),
		"store":    s.store.Snapshot(),
		"bus":      s.sync.BusSnapshot(),
	})
}

func (s *Server) listAudit(w http.ResponseWriter, req *http.Request) {
	entries, err := s.audit.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *Server) listMetrics(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"metrics": s.metrics.Snapshot(),
		"report":  s.metrics.Report(),
	})
}
