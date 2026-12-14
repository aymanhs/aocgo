package main

import (
	"aymanhs/aocgo/2019/intcode"
	"aymanhs/aocgo/kit"
)

// commands: 1 north, 2 south, 3 west, 4 east
var move = [5]kit.Point{{}, {Y: -1}, {Y: 1}, {X: -1}, {X: 1}}
var back = [5]int{0, 2, 1, 4, 3}

func main() {
	kit.Init()
	defer kit.Done()

	vm := intcode.New(kit.Ints(kit.Input()))
	open := map[kit.Point]bool{{}: true}
	seen := map[kit.Point]bool{{}: true}
	var oxygen kit.Point
	// depth-first walk of the whole maze, retracing each step
	var explore func(p kit.Point)
	explore = func(p kit.Point) {
		for c := 1; c <= 4; c++ {
			q := p.Add(move[c])
			if seen[q] {
				continue
			}
			seen[q] = true
			switch vm.Run(c)[0] {
			case 0:
				continue
			case 2:
				oxygen = q
			}
			open[q] = true
			explore(q)
			vm.Run(back[c])
		}
	}
	explore(kit.Point{})

	next := func(p kit.Point) []kit.Point {
		var out []kit.Point
		for _, q := range p.Neighbors4() {
			if open[q] {
				out = append(out, q)
			}
		}
		return out
	}
	kit.P1(kit.Reach([]kit.Point{{}}, next, -1)[oxygen])
	longest := 0
	for _, d := range kit.Reach([]kit.Point{oxygen}, next, -1) {
		longest = max(longest, d)
	}
	kit.P2(longest)
}
