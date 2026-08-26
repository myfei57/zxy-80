package main

import (
	"log"
	"net/http"
	"path/filepath"

	"genset/internal/audit"
	"genset/internal/avr"
	"genset/internal/breaker"
	"genset/internal/config"
	"genset/internal/console"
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

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	storage, err := store.New(filepath.Join(cfg.DataDir, "genset.json"))
	if err != nil {
		log.Fatal(err)
	}
	space := ns.Default()
	st := state.New()
	m := metrics.New()
	a := audit.NewRegistry(storage)
	f := fuel.NewService(storage, st)
	l := lube.NewService(a, storage, st)
	e := engine.NewMachine(l, f, a, storage, st, m)
	sy := sync.NewService(a, storage, st, m)
	b := breaker.NewService(l, sy, a, storage, st, m)
	g := gov.NewService(sy, a, storage, st, m)
	lo := load.NewService(b, g, a, storage, st, m)
	av := avr.NewService(b, a, storage, st, m)
	r := control.NewRunner(space, l, e, sy, b, g, lo, av, f, a, storage, st, m)
	p := probe.New(storage, m)
	server := console.New(cfg, space, storage, st, m, a, f, l, e, sy, b, g, lo, av, r, p)
	log.Printf("genset %s listening on %s", server.NamespaceLabel(), cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, server.Router()); err != nil {
		log.Fatal(err)
	}
}
