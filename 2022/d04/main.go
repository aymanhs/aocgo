package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	var contained, overlap int
	for _, l := range kit.Lines() {
		var x, y kit.Span
		kit.Scan(l, "%d-%d,%d-%d", &x.Lo, &x.Hi, &y.Lo, &y.Hi)
		if i, ok := x.Intersect(y); ok {
			overlap++
			if i == x || i == y {
				contained++
			}
		}
	}
	kit.P1(contained)
	kit.P2(overlap)
}
