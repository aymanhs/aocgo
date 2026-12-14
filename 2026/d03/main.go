package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	trees := g.FindAll(kit.Is('#'))
	has := map[kit.Point]bool{}
	for _, p := range trees {
		has[p] = true
	}
	// a square is an edge vector v from a corner p, turning left (r = v rotated 90°);
	// each square has exactly one edge with dx > 0, dy >= 0, so it is counted once
	var straight, any int
	for _, p := range trees {
		for _, q := range trees {
			v := kit.Point{X: q.X - p.X, Y: q.Y - p.Y}
			if v.X <= 0 || v.Y < 0 {
				continue
			}
			r := kit.Point{X: -v.Y, Y: v.X}
			if has[p.Add(r)] && has[q.Add(r)] {
				any++
				if v.Y == 0 {
					straight++
				}
			}
		}
	}
	kit.P1(straight)
	kit.P2(any)
}
