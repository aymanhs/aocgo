package main

import (
	"aymanhs/aocgo/kit"
)

type edge struct{ dist, doors int }

type state struct {
	Pos  [4]int // node index per robot, -1 = unused
	Keys int
}

func solve(g *kit.Grid[rune]) int {
	// nodes: robot starts first, then keys (bit = letter index)
	starts := g.FindAll(kit.Is('@'))
	nodes := append([]kit.Point(nil), starts...)
	keyNode := map[int]int{} // key bit -> node index
	all := 0
	for _, p := range g.FindAll(func(r rune) bool { return r >= 'a' && r <= 'z' }) {
		b := int(g.At(p) - 'a')
		keyNode[b] = len(nodes)
		nodes = append(nodes, p)
		all |= 1 << b
	}
	// edges[from][keybit] = shortest distance and doors on the way
	type acc struct{ dist, doors int }
	edges := make([]map[int]edge, len(nodes))
	for i, from := range nodes {
		res := kit.Walk([]kit.Point{from},
			func(p kit.Point) []kit.Point { return g.Neighbors(p, kit.Dirs4) },
			func(kit.Point) acc { return acc{} },
			func(a acc, _, to kit.Point) (acc, bool) {
				r := g.At(to)
				if r == '#' {
					return a, false
				}
				a.dist++
				if r >= 'A' && r <= 'Z' {
					a.doors |= 1 << int(r-'A')
				}
				return a, true
			}, nil)
		edges[i] = map[int]edge{}
		for p, a := range res {
			if r := g.At(p); r >= 'a' && r <= 'z' && p != from {
				edges[i][int(r-'a')] = edge{a.dist, a.doors}
			}
		}
	}
	var st state
	for i := range st.Pos {
		st.Pos[i] = -1
		if i < len(starts) {
			st.Pos[i] = i
		}
	}
	next := func(s state) []kit.Edge[state] {
		var out []kit.Edge[state]
		for i, n := range s.Pos {
			if n < 0 {
				continue
			}
			for b, e := range edges[n] {
				if s.Keys>>b&1 == 1 || e.doors&^s.Keys != 0 {
					continue
				}
				t := s
				t.Pos[i] = keyNode[b]
				t.Keys |= 1 << b
				out = append(out, kit.Edge[state]{To: t, Cost: e.dist})
			}
		}
		return out
	}
	dist, last, ok := kit.Dijkstra([]state{st}, next, func(s state) bool { return s.Keys == all })
	if !ok {
		panic("no route")
	}
	return dist[last]
}

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	g.Out = '#'
	kit.P1(solve(g))
	c := g.Find(kit.Is('@'))
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			r := '#'
			if dx != 0 && dy != 0 {
				r = '@'
			}
			g.Set(kit.Point{X: c.X + dx, Y: c.Y + dy}, r)
		}
	}
	kit.P2(solve(g))
}
