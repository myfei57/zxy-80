package sync

import "sync"

type bus struct {
	mu    sync.Mutex
	flags map[string]bool
	rev   int64
}

func newBus() *bus {
	return &bus{flags: map[string]bool{}}
}

func (b *bus) setReady(id string, ready bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.flags[id] = ready
	b.rev++
}

func (b *bus) ready(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.flags[id]
}

func (b *bus) allReady(ids []string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, id := range ids {
		if !b.flags[id] {
			return false
		}
	}
	return true
}

func (b *bus) version() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.rev
}

func (b *bus) snapshot() map[string]bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[string]bool, len(b.flags))
	for id, value := range b.flags {
		out[id] = value
	}
	return out
}

func (b *bus) clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.flags = map[string]bool{}
	b.rev++
}
