package state

import "sync"

type Registry struct {
	mu     sync.Mutex
	kv     map[string]string
	events []Event
	seq    int64
}

func New() *Registry {
	return &Registry{kv: map[string]string{}}
}

func stateKey(component string, key string) string {
	return component + ":" + key
}

func (r *Registry) Set(component string, key string, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.kv[stateKey(component, key)] = value
	r.seq++
}

func (r *Registry) Get(component string, key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.kv[stateKey(component, key)]
	return value, ok
}

func (r *Registry) Snapshot() map[string]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(r.kv))
	for key, value := range r.kv {
		out[key] = value
	}
	return out
}

func (r *Registry) Sequence() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seq
}
