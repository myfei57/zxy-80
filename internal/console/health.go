package console

import "net/http"

func (s *Server) health(w http.ResponseWriter, req *http.Request) {
	if err := s.probe.Check(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.probe.Status())
}
