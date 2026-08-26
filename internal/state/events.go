package state

import "time"

type Event struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	At      int64  `json:"at"`
}

func (r *Registry) AddEvent(kind string, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, Event{Kind: kind, Message: message, At: time.Now().UnixMilli()})
	if len(r.events) > 200 {
		r.events = r.events[len(r.events)-200:]
	}
}

func (r *Registry) Events() []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Event, len(r.events))
	copy(out, r.events)
	return out
}
