package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

type key struct{ i, g, run int } // position, groups completed, current run length

func count(s string, groups []int) int {
	s += "."
	f := kit.Memo(func(self func(key) int, k key) int {
		if k.i == len(s) {
			if k.g == len(groups) && k.run == 0 {
				return 1
			}
			return 0
		}
		t := 0
		if c := s[k.i]; c == '#' || c == '?' {
			if k.g < len(groups) && k.run < groups[k.g] {
				t += self(key{k.i + 1, k.g, k.run + 1})
			}
		}
		if c := s[k.i]; c == '.' || c == '?' {
			switch {
			case k.run == 0:
				t += self(key{k.i + 1, k.g, 0})
			case k.run == groups[k.g]:
				t += self(key{k.i + 1, k.g + 1, 0})
			}
		}
		return t
	})
	return f(key{})
}

func main() {
	kit.Init()
	defer kit.Done()

	var p1, p2 int
	for _, l := range kit.Lines() {
		s, g, _ := strings.Cut(l, " ")
		groups := kit.Ints(g)
		p1 += count(s, groups)
		var gs []int
		for i := 0; i < 5; i++ {
			gs = append(gs, groups...)
		}
		p2 += count(strings.Repeat(s+"?", 5)[:len(s)*5+4], gs)
	}
	kit.P1(p1)
	kit.P2(p2)
}
