package main

import "aymanhs/aocgo/kit"

var pipes = map[rune][]kit.Point{
	'|': {{X: 0, Y: -1}, {X: 0, Y: 1}}, '-': {{X: 1, Y: 0}, {X: -1, Y: 0}},
	'L': {{X: 0, Y: -1}, {X: 1, Y: 0}}, 'J': {{X: 0, Y: -1}, {X: -1, Y: 0}},
	'7': {{X: 0, Y: 1}, {X: -1, Y: 0}}, 'F': {{X: 0, Y: 1}, {X: 1, Y: 0}},
	'S': {{X: 0, Y: -1}, {X: 0, Y: 1}, {X: 1, Y: 0}, {X: -1, Y: 0}},
}

func main() {
	kit.Run(func() {
		g := kit.Runes(kit.Input())
		start := g.Find(kit.Is('S'))

		exits := func(p kit.Point) []kit.Point {
			var out []kit.Point
			for _, d := range pipes[g.At(p)] {
				out = append(out, p.Add(d))
			}
			return out
		}
		connects := func(from, to kit.Point) bool {
			for _, e := range exits(to) {
				if e == from {
					return true
				}
			}
			return false
		}
		// follow only pipes that connect back to the tile we came from
		next := func(p kit.Point) []kit.Point {
			var out []kit.Point
			for _, q := range exits(p) {
				if g.In(q) && connects(p, q) {
					out = append(out, q)
				}
			}
			return out
		}

		dist := kit.Reach([]kit.Point{start}, next, -1)
		far := 0
		for _, d := range dist {
			far = max(far, d)
		}
		g.Flood(dist)
		kit.Part(1, far)

		// the loop in order (path back to start through its first neighbour), then shoelace + Pick
		first := next(start)[0]
		loop := kit.Path([]kit.Point{first}, func(p kit.Point) []kit.Point {
			var out []kit.Point
			for _, q := range next(p) {
				if q != start || p != first {
					out = append(out, q)
				}
			}
			return out
		}, kit.Is(start))
		loop = append([]kit.Point{start}, loop[:len(loop)-1]...)
		n, a := len(loop), 0
		for i, p := range loop {
			q := loop[(i+1)%n]
			a += p.X*q.Y - q.X*p.Y
		}
		kit.Part(2, kit.Abs(a)/2-n/2+1)
	})
}
