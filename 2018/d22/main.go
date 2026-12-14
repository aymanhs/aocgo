package main

import "aymanhs/aocgo/kit"

const (
	neither = iota
	torch
	climb
)

// state: position + equipped tool. Tool t is allowed in region type r iff t != r
// (rocky=0 forbids neither, wet=1 forbids torch, narrow=2 forbids climbing).
type state struct {
	P    kit.Point
	Tool int
}

func main() {
	kit.Init()
	defer kit.Done()

	l := kit.Lines()
	depth := kit.Ints(l[0])[0]
	tp := kit.Ints(l[1])
	target := kit.Point{X: tp[0], Y: tp[1]}

	ero := map[kit.Point]int{}
	var erosion func(p kit.Point) int
	erosion = func(p kit.Point) int {
		if v, ok := ero[p]; ok {
			return v
		}
		var geo int
		switch {
		case p == target || p == kit.Point{}:
		case p.Y == 0:
			geo = p.X * 16807
		case p.X == 0:
			geo = p.Y * 48271
		default:
			geo = erosion(kit.Point{X: p.X - 1, Y: p.Y}) * erosion(kit.Point{X: p.X, Y: p.Y - 1})
		}
		v := (geo + depth) % 20183
		ero[p] = v
		return v
	}
	typ := func(p kit.Point) int { return erosion(p) % 3 }

	risk := 0
	for y := 0; y <= target.Y; y++ {
		for x := 0; x <= target.X; x++ {
			risk += typ(kit.Point{X: x, Y: y})
		}
	}
	kit.P1(risk)

	next := func(s state) []kit.Edge[state] {
		t := typ(s.P)
		var out []kit.Edge[state]
		for o := 0; o < 3; o++ {
			if o != s.Tool && o != t {
				out = append(out, kit.Edge[state]{To: state{s.P, o}, Cost: 7})
			}
		}
		for _, q := range s.P.Neighbors4() {
			if q.X >= 0 && q.Y >= 0 && s.Tool != typ(q) {
				out = append(out, kit.Edge[state]{To: state{q, s.Tool}, Cost: 1})
			}
		}
		return out
	}
	goal := state{target, torch}
	dist, _, ok := kit.Dijkstra([]state{{kit.Point{}, torch}}, next, func(s state) bool { return s == goal })
	if !ok {
		panic("no route")
	}
	kit.P2(dist[goal])
}
