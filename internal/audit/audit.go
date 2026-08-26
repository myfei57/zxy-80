package audit

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"genset/internal/store"
)

type Entry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
	At      int64  `json:"at"`
}

type Registry struct {
	store *store.Store
}

func NewRegistry(s *store.Store) *Registry {
	return &Registry{store: s}
}

func entriesKey() string {
	return "audit:entries"
}

func (r *Registry) Record(kind string, subject string, detail string) (Entry, error) {
	if kind == "" {
		return Entry{}, errors.New("audit kind is empty")
	}
	entry := Entry{
		ID:      uuid.NewString(),
		Kind:    kind,
		Subject: subject,
		Detail:  detail,
		At:      time.Now().UnixMilli(),
	}
	list, err := r.List()
	if err != nil {
		return Entry{}, err
	}
	list = append(list, entry)
	raw, err := json.Marshal(list)
	if err != nil {
		return Entry{}, err
	}
	if err := r.store.Put(entriesKey(), string(raw)); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

func (r *Registry) List() ([]Entry, error) {
	raw, ok := r.store.Get(entriesKey())
	if !ok || raw == "" {
		return []Entry{}, nil
	}
	var list []Entry
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, fmt.Errorf("decode audit entries: %w", err)
	}
	return list, nil
}
