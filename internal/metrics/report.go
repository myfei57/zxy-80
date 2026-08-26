package metrics

import "fmt"

func (r *Registry) Report() []string {
	names := r.Names()
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, fmt.Sprintf("%s=%d", name, r.Get(name)))
	}
	return out
}
