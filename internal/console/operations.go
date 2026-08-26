package console

import (
	"net/http"
)

type unitRequest struct {
	UnitID string `json:"unit_id"`
}

func (s *Server) parallel(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.control.Parallel(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "paralleled"})
}

func (s *Server) parallelAll(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, s.control.ParallelAll())
}

func (s *Server) stop(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.control.Stop(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (s *Server) stopAll(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, s.control.StopAll())
}

func (s *Server) hotRestart(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.control.HotRestart(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "restarted"})
}

func (s *Server) reset(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.control.Reset(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (s *Server) establishPressure(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.lube.Establish(body.UnitID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.lube.Summary(body.UnitID))
}

func (s *Server) lubeAlarm(w http.ResponseWriter, req *http.Request) {
	var body struct {
		UnitID string `json:"unit_id"`
		Set    bool   `json:"set"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	var err error
	if body.Set {
		err = s.lube.SetAlarm(body.UnitID)
	} else {
		err = s.lube.ClearAlarm(body.UnitID)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.lube.Summary(body.UnitID))
}

func (s *Server) recalibrate(w http.ResponseWriter, req *http.Request) {
	var body struct {
		UnitID  string `json:"unit_id"`
		Degrees int    `json:"degrees"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.sync.Recalibrate(body.UnitID, body.Degrees); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.sync.Summary(body.UnitID))
}

func (s *Server) checkFreq(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.sync.CheckFreq(body.UnitID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.sync.Summary(body.UnitID))
}

func (s *Server) persistSync(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.sync.Persist(body.UnitID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.sync.Summary(body.UnitID))
}

func (s *Server) closeBreaker(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.breaker.Close(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.breaker.Summary(body.UnitID))
}

func (s *Server) openBreaker(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.breaker.Open(body.UnitID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.breaker.Summary(body.UnitID))
}

func (s *Server) breakerTrip(w http.ResponseWriter, req *http.Request) {
	var body struct {
		UnitID string `json:"unit_id"`
		Clear  bool   `json:"clear"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	var err error
	if body.Clear {
		err = s.breaker.ClearTrip(body.UnitID)
	} else {
		err = s.breaker.Trip(body.UnitID)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.breaker.Summary(body.UnitID))
}

func (s *Server) adjustGov(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.gov.Adjust(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.gov.Summary(body.UnitID))
}

func (s *Server) govRetry(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.gov.Retry(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.gov.Summary(body.UnitID))
}

func (s *Server) govTarget(w http.ResponseWriter, req *http.Request) {
	var body struct {
		UnitID string  `json:"unit_id"`
		Hz     float64 `json:"hz"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.gov.SetTarget(body.UnitID, body.Hz); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.gov.Summary(body.UnitID))
}

func (s *Server) adjustLoad(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.load.Adjust(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.load.Summary(body.UnitID))
}

func (s *Server) loadReParallel(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.load.ReParallel(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.load.Summary(body.UnitID))
}

func (s *Server) loadReverseTrip(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.load.ReverseTrip(body.UnitID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.load.Summary(body.UnitID))
}

func (s *Server) breakerAngle(w http.ResponseWriter, req *http.Request) {
	var body struct {
		UnitID string `json:"unit_id"`
		Phase  int    `json:"phase"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"angle": s.breaker.Angle(body.UnitID, body.Phase)})
}

func (s *Server) excite(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.avr.Excite(body.UnitID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.avr.Summary(body.UnitID))
}

func (s *Server) deexcite(w http.ResponseWriter, req *http.Request) {
	var body unitRequest
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.avr.Deexcite(body.UnitID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.avr.Summary(body.UnitID))
}

func (s *Server) refuel(w http.ResponseWriter, req *http.Request) {
	var body struct {
		UnitID string `json:"unit_id"`
		Liters int    `json:"liters"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.fuel.Refuel(body.UnitID, body.Liters); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"level": s.fuel.Level(body.UnitID)})
}
