package probe

import (
	"time"

	"genset/internal/metrics"
	"genset/internal/store"
)

type Probe struct {
	store   *store.Store
	metrics *metrics.Registry
	started int64
}

func New(s *store.Store, m *metrics.Registry) *Probe {
	return &Probe{store: s, metrics: m, started: time.Now().Unix()}
}

func (p *Probe) Check() error {
	if _, ok := p.store.Get("probe:check"); ok {
		return nil
	}
	if err := p.store.Put("probe:check", "ok"); err != nil {
		return err
	}
	p.metrics.Inc("probe:check")
	return nil
}

func (p *Probe) Uptime() int64 {
	return time.Now().Unix() - p.started
}
