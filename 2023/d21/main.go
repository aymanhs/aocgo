package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Run(func() {
		g := kit.Runes(kit.Input())
		s := g.Find(kit.Is('S'))

		// p1: walls block, 64 steps, even distances
		d := kit.Reach([]kit.Point{s}, func(p kit.Point) []kit.Point {
			var out []kit.Point
			for _, q := range g.Neighbors(p, kit.Dirs4) {
				if g.At(q) != '#' {
					out = append(out, q)
				}
			}
			return out
		}, 64)
		n1 := 0
		for _, v := range d {
			if v%2 == 0 {
				n1++
			}
		}
		kit.Part(1, n1)

		// p2: infinite tiled grid, quadratic extrapolation over 3 tile widths
		n, target := g.W, 26501365
		r := target % n
		dist := kit.Reach([]kit.Point{s}, func(p kit.Point) []kit.Point {
			var out []kit.Point
			for _, dd := range kit.Dirs4 {
				if q := p.Add(dd); g.Wrap(q) != '#' {
					out = append(out, q)
				}
			}
			return out
		}, r+2*n)
		f := func(k int) int {
			steps, c := r+k*n, 0
			for _, v := range dist {
				if v <= steps && v%2 == steps%2 {
					c++
				}
			}
			return c
		}
		a, b, c, k := f(0), f(1), f(2), target/n
		kit.Part(2, a+k*(b-a)+k*(k-1)/2*(c-2*b+a))
	})
}
