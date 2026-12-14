package main

import "aymanhs/aocgo/kit"

// state: position + index into Dirs4 (0 = east)
type state struct {
	P kit.Point
	D int
}

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	g.Out = '#'
	s, e := g.Find(kit.Is('S')), g.Find(kit.Is('E'))

	next := func(st state) []kit.Edge[state] {
		out := []kit.Edge[state]{
			{To: state{st.P, (st.D + 1) % 4}, Cost: 1000},
			{To: state{st.P, (st.D + 3) % 4}, Cost: 1000},
		}
		if q := st.P.Add(kit.Dirs4[st.D]); g.At(q) != '#' {
			out = append(out, kit.Edge[state]{To: state{q, st.D}, Cost: 1})
		}
		return out
	}
	dist, preds, goals := kit.DijkstraAll([]state{{s, 0}}, next, func(st state) bool { return st.P == e })
	kit.P1(dist[goals[0]])

	tiles := map[kit.Point]bool{}
	for st := range kit.Back(preds, goals) {
		tiles[st.P] = true
	}
	kit.P2(len(tiles))
}
