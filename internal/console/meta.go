package console

import (
	"net/http"
	"strconv"
)

func (s *Server) meta(w http.ResponseWriter, req *http.Request) {
	alarmCount, _ := s.audit.CountByKind("lube:alarm")
	tripCount, _ := s.audit.CountByKind("breaker:trip")
	latest, found, _ := s.audit.Latest("lube:alarm")
	latestID := ""
	if found {
		latestID = latest.ID
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":        "genset",
		"label":       s.NamespaceLabel(),
		"units":       s.ns.Units(),
		"store_count": s.store.Count(),
		"alarms":      alarmCount,
		"trips":       tripCount,
		"latest_alarm": latestID,
		"uptime":      s.probe.Uptime(),
		"version":     "zxy-80-" + strconv.Itoa(len(s.ns.Units())),
	})
}
