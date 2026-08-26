package console

import (
	"genset/internal/audit"
	"genset/internal/avr"
	"genset/internal/breaker"
	"genset/internal/config"
	"genset/internal/control"
	"genset/internal/engine"
	"genset/internal/fuel"
	"genset/internal/gov"
	"genset/internal/load"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/ns"
	"genset/internal/probe"
	"genset/internal/state"
	"genset/internal/store"
	"genset/internal/sync"
)

type Server struct {
	cfg     config.Config
	ns      *ns.Namespace
	store   *store.Store
	state   *state.Registry
	metrics *metrics.Registry
	audit   *audit.Registry
	fuel    *fuel.Service
	lube    *lube.Service
	engine  *engine.Machine
	sync    *sync.Service
	breaker *breaker.Service
	gov     *gov.Service
	load    *load.Service
	avr     *avr.Service
	control *control.Runner
	probe   *probe.Probe
}

func New(
	cfg config.Config,
	space *ns.Namespace,
	s *store.Store,
	st *state.Registry,
	m *metrics.Registry,
	a *audit.Registry,
	f *fuel.Service,
	l *lube.Service,
	e *engine.Machine,
	sy *sync.Service,
	b *breaker.Service,
	g *gov.Service,
	lo *load.Service,
	av *avr.Service,
	r *control.Runner,
	p *probe.Probe,
) *Server {
	return &Server{
		cfg:     cfg,
		ns:      space,
		store:   s,
		state:   st,
		metrics: m,
		audit:   a,
		fuel:    f,
		lube:    l,
		engine:  e,
		sync:    sy,
		breaker: b,
		gov:     g,
		load:    lo,
		avr:     av,
		control: r,
		probe:   p,
	}
}

func (s *Server) NamespaceLabel() string {
	return "genset-console"
}
