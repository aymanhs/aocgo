package main

import "aymanhs/aocgo/kit"

// state: position + time mod the blizzards' period
type state struct {
	P kit.Point
	T int
}

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	g.Out = '#'
	iw, ih := g.W-2, g.H-2
	period := kit.LCM(iw, ih)
	// a blizzard is on (x,y) at time t iff its start was t cells upwind
	free := func(p kit.Point, t int) bool {
		if g.At(p) == '#' {
			return false
		}
		if p.Y == 0 || p.Y == g.H-1 {
			return true
		}
		at := func(x, y int, r rune) bool { return g.At(kit.Point{X: x, Y: y}) == r }
		return !at(kit.Mod(p.X-1-t, iw)+1, p.Y, '>') &&
			!at(kit.Mod(p.X-1+t, iw)+1, p.Y, '<') &&
			!at(p.X, kit.Mod(p.Y-1-t, ih)+1, 'v') &&
			!at(p.X, kit.Mod(p.Y-1+t, ih)+1, '^')
	}
	next := func(s state) []state {
		var out []state
		for _, d := range append([]kit.Point{{}}, kit.Dirs4...) {
			q := s.P.Add(d)
			if free(q, s.T+1) {
				out = append(out, state{q, (s.T + 1) % period})
			}
		}
		return out
	}
	start, end := kit.Point{X: 1}, kit.Point{X: g.W - 2, Y: g.H - 1}
	t := 0
	trip := func(from, to kit.Point) {
		p := kit.Path([]state{{from, t % period}}, next, func(s state) bool { return s.P == to })
		if p == nil {
			panic("no route")
		}
		t += len(p) - 1
	}
	trip(start, end)
	kit.P1(t)
	trip(end, start)
	trip(start, end)
	kit.P2(t)
}
