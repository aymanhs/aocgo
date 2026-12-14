package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	adj := map[string][]string{}
	for _, l := range kit.Lines() {
		a, rest, _ := strings.Cut(l, ": ")
		for _, b := range strings.Fields(rest) {
			adj[a] = append(adj[a], b)
			adj[b] = append(adj[b], a)
		}
	}
	// the cut is three wires, so a node on the far side has at most three edge-disjoint
	// routes from the source while one on the same side has more: unit max-flow to find it
	var src string
	for n := range adj {
		src = n
		break
	}
	type edge struct{ a, b string }
	for t := range adj {
		if t == src {
			continue
		}
		used := map[edge]int{} // net flow a->b
		flow := 0
		for flow <= 3 {
			// BFS for an augmenting path in the residual graph
			path := kit.Path([]string{src}, func(n string) []string {
				var out []string
				for _, m := range adj[n] {
					if used[edge{n, m}] < 1 {
						out = append(out, m)
					}
				}
				return out
			}, func(n string) bool { return n == t })
			if path == nil {
				break
			}
			for i := 0; i+1 < len(path); i++ {
				a, b := path[i], path[i+1]
				used[edge{a, b}]++
				used[edge{b, a}]--
			}
			flow++
		}
		if flow == 3 {
			side := kit.Reach([]string{src}, func(n string) []string {
				var out []string
				for _, m := range adj[n] {
					if used[edge{n, m}] < 1 {
						out = append(out, m)
					}
				}
				return out
			}, -1)
			kit.P1(len(side) * (len(adj) - len(side)))
			return
		}
	}
	panic("no 3-wire cut")
}
