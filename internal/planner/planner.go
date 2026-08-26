package planner

import (
	"sort"
	"strconv"
	"strings"
)

type Plan struct {
	Ready    []string `json:"ready"`
	Blocked  []string `json:"blocked"`
	Running  []string `json:"running"`
	Parallel []string `json:"parallel"`
	TotalKW  int      `json:"total_kw"`
	ShareSum float64  `json:"share_sum"`
}

func Build(ids []string, stateOf func(string) map[string]any) Plan {
	plan := Plan{}
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	for _, id := range sorted {
		st := stateOf(id)
		engine, _ := st["engine"].(map[string]string)
		breaker, _ := st["breaker"].(map[string]string)
		load, _ := st["load"].(map[string]string)
		gov, _ := st["gov"].(map[string]string)
		if engine["status"] == "running" {
			plan.Running = append(plan.Running, id)
		}
		if breaker["closed"] == "true" {
			plan.Parallel = append(plan.Parallel, id)
		}
		switch {
		case engine["status"] == "running" && breaker["closed"] == "true":
		case engine["denied"] == "true" || breaker["parallel_blocked"] == "true":
			plan.Blocked = append(plan.Blocked, id)
		default:
			plan.Ready = append(plan.Ready, id)
		}
		if kw, err := strconv.Atoi(load["kw"]); err == nil {
			plan.TotalKW += kw
		}
		if share, err := strconv.ParseFloat(gov["share"], 64); err == nil {
			plan.ShareSum += share
		}
	}
	return plan
}

func Summary(plan Plan) string {
	return "ready=" + strings.Join(plan.Ready, ",") +
		" running=" + strings.Join(plan.Running, ",") +
		" parallel=" + strings.Join(plan.Parallel, ",") +
		" blocked=" + strings.Join(plan.Blocked, ",")
}
