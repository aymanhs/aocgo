package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	for n := 1; ; n++ {
		moved := false
		for _, c := range []struct {
			r rune
			d kit.Point
		}{{'>', kit.Point{X: 1}}, {'v', kit.Point{Y: 1}}} {
			ng := g.Copy()
			for _, p := range g.FindAll(kit.Is(c.r)) {
				q := p.Add(c.d)
				q = kit.Point{X: q.X % g.W, Y: q.Y % g.H}
				if g.At(q) == '.' {
					ng.Set(p, '.')
					ng.Set(q, c.r)
					moved = true
				}
			}
			g = ng
		}
		if !moved {
			kit.P1(n)
			return
		}
	}
}
