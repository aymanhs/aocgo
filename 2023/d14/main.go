package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	g0 := kit.Runes()
	w := g0.W
	grid := func(s string) *kit.Grid[rune] {
		g := kit.NewGrid[rune](w, len(s)/w)
		copy(g.Cells, []rune(s))
		return g
	}
	// roll every rock towards d (a unit direction)
	tilt := func(g *kit.Grid[rune], d kit.Point) {
		ps := g.FindAll(kit.Is('O'))
		// process the rocks nearest the wall first
		sort.Slice(ps, func(i, j int) bool {
			return ps[i].X*d.X+ps[i].Y*d.Y > ps[j].X*d.X+ps[j].Y*d.Y
		})
		for _, p := range ps {
			g.Set(p, '.')
			for g.At(p.Add(d)) == '.' {
				p = p.Add(d)
			}
			g.Set(p, 'O')
		}
	}
	load := func(g *kit.Grid[rune]) int {
		t := 0
		for _, p := range g.FindAll(kit.Is('O')) {
			t += g.H - p.Y
		}
		return t
	}
	north := kit.Point{Y: -1}
	g := grid(string(g0.Cells))
	g.Out = '#'
	tilt(g, north)
	kit.P1(load(g))

	spin := func(s string) string {
		g := grid(s)
		g.Out = '#'
		for _, d := range []kit.Point{{Y: -1}, {X: -1}, {Y: 1}, {X: 1}} {
			tilt(g, d)
		}
		return string(g.Cells)
	}
	kit.P2(load(grid(kit.Iterate(string(g0.Cells), spin, 1_000_000_000))))
}
