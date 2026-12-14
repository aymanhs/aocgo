package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	var pts [10]kit.Point
	n := 0
	g.Each(func(p kit.Point, r rune) {
		if r >= '0' && r <= '9' {
			pts[r-'0'] = p
			n = max(n, int(r-'0')+1)
		}
	})
	var d [10][10]int
	for i := 0; i < n; i++ {
		dist := g.Reach(pts[i], func(r rune) bool { return r != '#' }, -1)
		for j := 0; j < n; j++ {
			d[i][j] = dist[pts[j]]
		}
	}
	// shortest route from 0 through every other location, optionally back to 0
	best := [2]int{1 << 62, 1 << 62}
	var walk func(at, seen, cost int)
	walk = func(at, seen, cost int) {
		if seen == 1<<n-1 {
			best[0] = min(best[0], cost)
			best[1] = min(best[1], cost+d[at][0])
			return
		}
		for j := 1; j < n; j++ {
			if seen>>j&1 == 0 {
				walk(j, seen|1<<j, cost+d[at][j])
			}
		}
	}
	walk(0, 1, 0)
	kit.P1(best[0])
	kit.P2(best[1])
}
