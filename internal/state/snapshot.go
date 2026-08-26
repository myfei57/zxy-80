package state

import "sort"

func (r *Registry) Keys(component string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	prefix := component + ":"
	keys := []string{}
	for key := range r.kv {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}
