package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Digits()
	solve := func(g *kit.Grid[int]) int {
		dist, last, ok := kit.Dijkstra([]kit.Point{{}}, func(p kit.Point) []kit.Edge[kit.Point] {
			var out []kit.Edge[kit.Point]
			for _, q := range g.Neighbors(p, kit.Dirs4) {
				out = append(out, kit.Edge[kit.Point]{To: q, Cost: g.At(q)})
			}
			return out
		}, func(p kit.Point) bool { return p.X == g.W-1 && p.Y == g.H-1 })
		if !ok {
			panic("no route")
		}
		return dist[last]
	}
	kit.P1(solve(g))

	big := kit.NewGrid[int](g.W*5, g.H*5)
	for y := 0; y < big.H; y++ {
		for x := 0; x < big.W; x++ {
			v := g.At(kit.Point{X: x % g.W, Y: y % g.H}) + x/g.W + y/g.H
			big.Set(kit.Point{X: x, Y: y}, (v-1)%9+1)
		}
	}
	kit.P2(solve(big))
}
