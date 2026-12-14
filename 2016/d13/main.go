package main

import (
	"math/bits"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	fav := kit.Ints(kit.Input())[0]
	open := func(p kit.Point) bool {
		x, y := p.X, p.Y
		return p.X >= 0 && p.Y >= 0 && bits.OnesCount(uint(x*x+3*x+2*x*y+y+y*y+fav))%2 == 0
	}
	next := func(p kit.Point) []kit.Point {
		var out []kit.Point
		for _, q := range p.Neighbors4() {
			if open(q) {
				out = append(out, q)
			}
		}
		return out
	}
	start := []kit.Point{{X: 1, Y: 1}}
	target := kit.Point{X: 31, Y: 39}
	kit.P1(len(kit.Path(start, next, func(p kit.Point) bool { return p == target })) - 1)
	kit.P2(len(kit.Reach(start, next, 50)))
}
