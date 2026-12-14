package main

import (
	"regexp"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	name := regexp.MustCompile(`[A-Z]{2}`)
	flow := map[string]int{}
	tunnels := map[string][]string{}
	for _, l := range kit.Lines() {
		ns := name.FindAllString(l, -1)
		flow[ns[0]] = kit.Ints(l)[0]
		tunnels[ns[0]] = ns[1:]
	}
	// valves worth opening get a bit; distances come from BFS between them and AA
	var useful []string
	for v, f := range flow {
		if f > 0 {
			useful = append(useful, v)
		}
	}
	next := func(v string) []string { return tunnels[v] }
	dist := map[string]map[string]int{}
	for _, v := range append([]string{"AA"}, useful...) {
		dist[v] = kit.Reach([]string{v}, next, -1)
	}
	// best[mask] = most pressure released having opened exactly the valves in mask
	explore := func(limit int) map[int]int {
		best := map[int]int{}
		var dfs func(at string, left, mask, total int)
		dfs = func(at string, left, mask, total int) {
			best[mask] = max(best[mask], total)
			for i, v := range useful {
				if l := left - dist[at][v] - 1; mask>>i&1 == 0 && l > 0 {
					dfs(v, l, mask|1<<i, total+l*flow[v])
				}
			}
		}
		dfs("AA", limit, 0, 0)
		return best
	}
	one := 0
	for _, t := range explore(30) {
		one = max(one, t)
	}
	kit.P1(one)
	two := 0
	b := explore(26)
	for m1, t1 := range b {
		for m2, t2 := range b {
			if m1&m2 == 0 {
				two = max(two, t1+t2)
			}
		}
	}
	kit.P2(two)
}
