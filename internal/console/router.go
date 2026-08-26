package console

import (
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
)

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	serveFile := func(page string) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			http.ServeFile(w, req, filepath.Join(s.cfg.WebDir, page))
		}
	}
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/gens.html", http.StatusFound)
	})
	r.Get("/gens.html", serveFile("gens.html"))
	r.Get("/sync.html", serveFile("sync.html"))
	r.Get("/load.html", serveFile("load.html"))
	r.Get("/alarms.html", serveFile("alarms.html"))
	r.Get("/api/health", s.health)
	r.Get("/api/state", s.stateView)
	r.Get("/api/units", s.listUnits)
	r.Get("/api/audit", s.listAudit)
	r.Get("/api/metrics", s.listMetrics)
	r.Get("/api/summary", s.summary)
	r.Get("/api/report", s.report)
	r.Get("/api/meta", s.meta)
	r.Post("/api/parallel", s.parallel)
	r.Post("/api/parallel-all", s.parallelAll)
	r.Post("/api/stop", s.stop)
	r.Post("/api/stop-all", s.stopAll)
	r.Post("/api/hot-restart", s.hotRestart)
	r.Post("/api/reset", s.reset)
	r.Post("/api/lube/establish", s.establishPressure)
	r.Post("/api/lube/alarm", s.lubeAlarm)
	r.Post("/api/sync/recalibrate", s.recalibrate)
	r.Post("/api/sync/check-freq", s.checkFreq)
	r.Post("/api/sync/persist", s.persistSync)
	r.Post("/api/breaker/close", s.closeBreaker)
	r.Post("/api/breaker/open", s.openBreaker)
	r.Post("/api/breaker/trip", s.breakerTrip)
	r.Post("/api/gov/adjust", s.adjustGov)
	r.Post("/api/gov/retry", s.govRetry)
	r.Post("/api/gov/target", s.govTarget)
	r.Post("/api/load/adjust", s.adjustLoad)
	r.Post("/api/load/re-parallel", s.loadReParallel)
	r.Post("/api/load/reverse-trip", s.loadReverseTrip)
	r.Post("/api/avr/excite", s.excite)
	r.Post("/api/avr/deexcite", s.deexcite)
	r.Get("/api/breaker/angle", s.breakerAngle)
	r.Post("/api/fuel/refuel", s.refuel)
	return r
}
