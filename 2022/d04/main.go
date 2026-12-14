package main

import (
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

func span(s string) kit.Span {
	a, b, _ := strings.Cut(s, "-")
	lo, _ := strconv.Atoi(a)
	hi, _ := strconv.Atoi(b)
	return kit.Span{Lo: lo, Hi: hi}
}

func main() {
	kit.Init()
	defer kit.Done()

	var contained, overlap int
	for _, l := range kit.Lines() {
		a, b, _ := strings.Cut(l, ",")
		x, y := span(a), span(b)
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
