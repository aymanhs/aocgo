package main

import "aymanhs/aocgo/kit"

type state struct {
	P kit.Point
	D int // index into Dirs4, 0 = east; up is 3
}

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	g.Out = 'X' // leaving the map
	start := state{g.Find(kit.Is('^')), 3}

	// walk until leaving the map (looped=false) or repeating a state (looped=true)
	walk := func(visit func(kit.Point)) (looped bool) {
		seen := map[state]bool{}
		for s := start; ; {
			if seen[s] {
				return true
			}
			seen[s] = true
			if visit != nil {
				visit(s.P)
			}
			switch q := s.P.Add(kit.Dirs4[s.D]); g.At(q) {
			case 'X':
				return false
			case '#':
				s.D = (s.D + 1) % 4
			default:
				s.P = q
			}
		}
	}
	path := map[kit.Point]bool{}
	walk(func(p kit.Point) { path[p] = true })
	kit.P1(len(path))

	n := 0
	for p := range path {
		if p == start.P {
			continue
		}
		g.Set(p, '#')
		if walk(nil) {
			n++
		}
		g.Set(p, '.')
	}
	kit.P2(n)
}
