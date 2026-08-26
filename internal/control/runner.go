package control

import (
	"genset/internal/audit"
	"genset/internal/avr"
	"genset/internal/breaker"
	"genset/internal/engine"
	"genset/internal/fuel"
	"genset/internal/gov"
	"genset/internal/load"
	"genset/internal/lube"
	"genset/internal/metrics"
	"genset/internal/ns"
	"genset/internal/state"
	"genset/internal/store"
	"genset/internal/sync"
)

type Runner struct {
	ns      *ns.Namespace
	lube    *lube.Service
	engine  *engine.Machine
	sync    *sync.Service
	breaker *breaker.Service
	gov     *gov.Service
	load    *load.Service
	avr     *avr.Service
	fuel    *fuel.Service
	audit   *audit.Registry
	store   *store.Store
	state   *state.Registry
	metrics *metrics.Registry
}

func NewRunner(
	space *ns.Namespace,
	l *lube.Service,
	e *engine.Machine,
	sy *sync.Service,
	b *breaker.Service,
	g *gov.Service,
	lo *load.Service,
	a *avr.Service,
	f *fuel.Service,
	ad *audit.Registry,
	s *store.Store,
	st *state.Registry,
	m *metrics.Registry,
) *Runner {
	return &Runner{
		ns:      space,
		lube:    l,
		engine:  e,
		sync:    sy,
		breaker: b,
		gov:     g,
		load:    lo,
		avr:     a,
		fuel:    f,
		audit:   ad,
		store:   s,
		state:   st,
		metrics: m,
	}
}
