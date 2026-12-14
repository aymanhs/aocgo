package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

const colors = "roygbv"

func main() {
	kit.Init()
	defer kit.Done()

	prog := kit.Input()
	// distance from waypoint cur to the next waypoint of colour t (1..6)
	dist := func(cur, t int) int { return kit.Mod(t-cur-1, 6) + 1 }

	total, cur := 0, 0
	for _, c := range prog {
		t := strings.IndexRune(colors, c)
		total += dist(cur, t)
		cur = t
	}
	kit.P1(total)

	var left [6]int
	for _, c := range prog {
		left[strings.IndexRune(colors, c)]++
	}
	total, cur = 0, 0
	for range prog {
		best, bd := -1, 0
		for t := range left {
			if d := dist(cur, t); left[t] > 0 && d > bd {
				best, bd = t, d
			}
		}
		left[best]--
		total += bd
		cur = best
	}
	kit.P2(total)
}
