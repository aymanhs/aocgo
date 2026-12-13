package main

import "aymanhs/aocgo/kit"

type beam struct{ P, D kit.Point }

func main() {
	kit.Run(func() {
		g := kit.Runes(kit.Input())

		energized := func(start beam) (int, map[beam]int) {
			next := func(s beam) []beam {
				dx, dy := s.D.X, s.D.Y
				outs := []kit.Point{s.D}
				switch c := g.At(s.P); {
				case c == '/':
					outs = []kit.Point{{X: -dy, Y: -dx}}
				case c == '\\':
					outs = []kit.Point{{X: dy, Y: dx}}
				case c == '|' && dx != 0:
					outs = []kit.Point{{X: 0, Y: -1}, {X: 0, Y: 1}}
				case c == '-' && dy != 0:
					outs = []kit.Point{{X: -1, Y: 0}, {X: 1, Y: 0}}
				}
				var res []beam
				for _, o := range outs {
					if q := s.P.Add(o); g.In(q) {
						res = append(res, beam{q, o})
					}
				}
				return res
			}
			seen := kit.Reach([]beam{start}, next, -1)
			cells := map[kit.Point]bool{}
			for s := range seen {
				cells[s.P] = true
			}
			return len(cells), seen
		}

		n, seen := energized(beam{kit.Point{X: 0, Y: 0}, kit.Point{X: 1, Y: 0}})
		g.Flood(kit.MinDist(seen, func(b beam) kit.Point { return b.P }))
		kit.Part(1, n)

		best := 0
		try := func(p, d kit.Point) { n, _ := energized(beam{p, d}); best = max(best, n) }
		for i := 0; i < g.W; i++ {
			try(kit.Point{X: i, Y: 0}, kit.Point{X: 0, Y: 1})
			try(kit.Point{X: i, Y: g.H - 1}, kit.Point{X: 0, Y: -1})
		}
		for j := 0; j < g.H; j++ {
			try(kit.Point{X: 0, Y: j}, kit.Point{X: 1, Y: 0})
			try(kit.Point{X: g.W - 1, Y: j}, kit.Point{X: -1, Y: 0})
		}
		kit.Part(2, best)
	})
}
