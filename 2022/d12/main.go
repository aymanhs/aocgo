package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	s, e := g.Find(kit.Is('S')), g.Find(kit.Is('E'))
	g.Set(s, 'a')
	g.Set(e, 'z')
	// up: climb at most one; down (from the end): descend at most one
	up := func(p kit.Point) []kit.Point {
		var out []kit.Point
		for _, q := range g.Neighbors(p, kit.Dirs4) {
			if g.At(q) <= g.At(p)+1 {
				out = append(out, q)
			}
		}
		return out
	}
	down := func(p kit.Point) []kit.Point {
		var out []kit.Point
		for _, q := range g.Neighbors(p, kit.Dirs4) {
			if g.At(p) <= g.At(q)+1 {
				out = append(out, q)
			}
		}
		return out
	}
	kit.P1(len(kit.Path([]kit.Point{s}, up, func(p kit.Point) bool { return p == e })) - 1)
	kit.P2(len(kit.Path([]kit.Point{e}, down, func(p kit.Point) bool { return g.At(p) == 'a' })) - 1)
}
