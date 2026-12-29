package engine

import (
	"fmt"
	"sort"
)

type Service struct {
	Name    string
	Depends []string
	Surge   int
}
type Report struct {
	Waves, Rollback [][]string
	Failed          bool
}

func Rollout(input []Service, budget int, healthy func([]string) bool) (Report, error) {
	if healthy == nil && len(input) != 0 {
		return Report{}, fmt.Errorf("missing health check")
	}
	graph := map[string]Service{}
	incoming := map[string]int{}
	children := map[string][]string{}
	for _, n := range input {
		if _, ok := graph[n.Name]; ok || n.Name == "" || n.Surge < 1 || n.Surge > budget {
			return Report{}, fmt.Errorf("invalid service")
		}
		graph[n.Name] = n
		incoming[n.Name] = len(n.Depends)
	}
	for _, n := range input {
		for _, d := range n.Depends {
			if _, ok := graph[d]; !ok {
				return Report{}, fmt.Errorf("unknown dependency")
			}
			children[d] = append(children[d], n.Name)
		}
	}
	var plan [][]string
	for len(incoming) > 0 {
		var ready []string
		for k, v := range incoming {
			if v == 0 {
				ready = append(ready, k)
			}
		}
		if len(ready) == 0 {
			return Report{}, fmt.Errorf("cycle")
		}
		sort.Strings(ready)
		left := budget
		var wave []string
		for _, name := range ready {
			if cost := graph[name].Surge; cost <= left {
				wave = append(wave, name)
				left -= cost
				delete(incoming, name)
				for _, k := range children[name] {
					incoming[k]--
				}
			}
		}
		plan = append(plan, wave)
	}
	var r Report
	for _, w := range plan {
		r.Waves = append(r.Waves, w)
		if !healthy(append([]string(nil), w...)) {
			r.Failed = true
			for i := len(r.Waves) - 1; i >= 0; i-- {
				r.Rollback = append(r.Rollback, append([]string(nil), r.Waves[i]...))
			}
			break
		}
	}
	return r, nil
}
