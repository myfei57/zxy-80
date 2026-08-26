package sync

type bus struct {
	flags map[string]bool
	rev   int64
}

func newBus() *bus {
	return &bus{flags: map[string]bool{}}
}

func (b *bus) setReady(id string, ready bool) {
	b.flags[id] = ready
	b.rev++
}

func (b *bus) ready(id string) bool {
	return b.flags[id]
}

func (b *bus) allReady(ids []string) bool {
	for _, id := range ids {
		if !b.flags[id] {
			return false
		}
	}
	return true
}

func (b *bus) version() int64 {
	return b.rev
}

func (b *bus) snapshot() map[string]bool {
	out := make(map[string]bool, len(b.flags))
	for id, value := range b.flags {
		out[id] = value
	}
	return out
}

func (b *bus) clear() {
	b.flags = map[string]bool{}
	b.rev++
}
