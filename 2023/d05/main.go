package main

import "aymanhs/aocgo/kit"

type rule struct {
	src   kit.Span
	shift int
}

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	seeds := kit.Ints(sec[0][0])
	var maps [][]rule
	for _, s := range sec[1:] {
		var m []rule
		for _, l := range s[1:] {
			n := kit.Ints(l)
			m = append(m, rule{kit.Span{Lo: n[1], Hi: n[1] + n[2] - 1}, n[0] - n[1]})
		}
		maps = append(maps, m)
	}
	// push spans through every map, splitting at rule boundaries
	lowest := func(spans []kit.Span) int {
		for _, m := range maps {
			var out []kit.Span
			rest := spans
			for _, r := range m {
				var left []kit.Span
				for _, s := range rest {
					if i, ok := s.Intersect(r.src); ok {
						out = append(out, kit.Span{Lo: i.Lo + r.shift, Hi: i.Hi + r.shift})
					}
					left = append(left, s.Sub(r.src)...)
				}
				rest = left
			}
			spans = append(out, rest...)
		}
		low := spans[0].Lo
		for _, s := range spans {
			low = min(low, s.Lo)
		}
		return low
	}
	var one, two []kit.Span
	for i := 0; i < len(seeds); i += 2 {
		one = append(one, kit.Span{Lo: seeds[i], Hi: seeds[i]}, kit.Span{Lo: seeds[i+1], Hi: seeds[i+1]})
		two = append(two, kit.Span{Lo: seeds[i], Hi: seeds[i] + seeds[i+1] - 1})
	}
	kit.P1(lowest(one))
	kit.P2(lowest(two))
}
