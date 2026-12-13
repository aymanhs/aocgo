package main

import "aymanhs/aocgo/kit"

// state: position + axis of the last move; an edge is a whole straight run of lo..hi blocks
type state struct {
	P    kit.Point
	Axis int
}

func main() {
	kit.Run(func() {
		g := kit.Digits(kit.Input())
		solve := func(lo, hi int) int {
			next := func(s state) []kit.Edge[state] {
				var out []kit.Edge[state]
				for _, d := range kit.Dirs4 {
					a := 1
					if d.X != 0 {
						a = 0
					}
					if a == s.Axis {
						continue
					}
					cost, p := 0, s.P
					for k := 1; k <= hi; k++ {
						p = p.Add(d)
						if !g.In(p) {
							break
						}
						cost += g.At(p)
						if k >= lo {
							out = append(out, kit.Edge[state]{To: state{p, a}, Cost: cost})
						}
					}
				}
				return out
			}
			t := kit.Point{X: g.W - 1, Y: g.H - 1}
			dist, last, ok := kit.Dijkstra([]state{{kit.Point{}, 0}, {kit.Point{}, 1}}, next, func(s state) bool { return s.P == t })
			if !ok {
				panic("no route")
			}
			return dist[last]
		}
		kit.Part(1, solve(1, 3))
		kit.Part(2, solve(4, 10))
	})
}
