package probe

import "strconv"

func (p *Probe) Status() map[string]string {
	return map[string]string{
		"status": "ok",
		"uptime": strconv.FormatInt(p.Uptime(), 10),
	}
}
