package ns

import (
	"errors"
	"sort"
	"sync"
)

type Namespace struct {
	mu    sync.Mutex
	units map[string]bool
}

func New() *Namespace {
	return &Namespace{units: map[string]bool{}}
}

func (n *Namespace) Register(id string) error {
	if id == "" {
		return errors.New("unit id is empty")
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.units[id] {
		return errors.New("unit already registered")
	}
	n.units[id] = true
	return nil
}

func (n *Namespace) Contains(id string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.units[id]
}

func (n *Namespace) Units() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	ids := make([]string, 0, len(n.units))
	for id := range n.units {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (n *Namespace) Count() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.units)
}
