package main

import (
	"fmt"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	adj := map[int][]int{}
	for _, l := range kit.Lines() {
		a, rest, _ := strings.Cut(l, "-")
		id := kit.Ints(a)[0]
		for _, b := range kit.Ints(rest) {
			adj[id] = append(adj[id], b)
			adj[b] = append(adj[b], id)
		}
	}
	next := func(n int) []int { return adj[n] }
	side := kit.ISqrt(len(adj))

	// corners have two wires; two corners one side apart pin down (x, y) by distances
	var c1, c2 int
	for n, a := range adj {
		if len(a) == 2 && (c1 == 0 || n < c1) {
			c1 = n
		}
	}
	d1 := kit.Reach([]int{c1}, next, -1)
	for n, a := range adj {
		if len(a) == 2 && d1[n] == side-1 {
			c2 = n
		}
	}
	d2 := kit.Reach([]int{c2}, next, -1)
	at := func(n int) kit.Point {
		x := (d1[n] - d2[n] + side - 1) / 2
		return kit.Point{X: x, Y: d1[n] - x}
	}

	mid := (side - 1) / 2
	for n := range adj {
		if at(n) == (kit.Point{X: mid, Y: mid}) {
			kit.P1(n)
		}
	}

	// the 8 flips/rotations; keep the one that, after shifting, lands 1, 2 and 3 on target
	target := map[int]kit.Point{1: {X: 47, Y: 30}, 2: {X: 29, Y: 59}, 3: {X: 56, Y: 35}}
	syms := []func(kit.Point) kit.Point{
		func(p kit.Point) kit.Point { return kit.Point{X: p.X, Y: p.Y} },
		func(p kit.Point) kit.Point { return kit.Point{X: -p.X, Y: p.Y} },
		func(p kit.Point) kit.Point { return kit.Point{X: p.X, Y: -p.Y} },
		func(p kit.Point) kit.Point { return kit.Point{X: -p.X, Y: -p.Y} },
		func(p kit.Point) kit.Point { return kit.Point{X: p.Y, Y: p.X} },
		func(p kit.Point) kit.Point { return kit.Point{X: -p.Y, Y: p.X} },
		func(p kit.Point) kit.Point { return kit.Point{X: p.Y, Y: -p.X} },
		func(p kit.Point) kit.Point { return kit.Point{X: -p.Y, Y: -p.X} },
	}
	for _, s := range syms {
		o := s(at(1))
		shift := kit.Point{X: target[1].X - o.X, Y: target[1].Y - o.Y}
		place := func(n int) kit.Point { return s(at(n)).Add(shift) }
		if place(2) == target[2] && place(3) == target[3] {
			p := place(2026)
			kit.P2(fmt.Sprintf("%d,%d", p.X, p.Y))
			return
		}
	}
	panic("no orientation fits")
}
