package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	g0 := kit.Runes()
	w := g0.W
	// state: the cells as a string, so it is comparable
	step := func(s string) string {
		g := kit.NewGrid[rune](w, len(s)/w)
		copy(g.Cells, []rune(s))
		n := g.Copy()
		g.Each(func(p kit.Point, v rune) {
			var tree, yard int
			for _, q := range g.Neighbors(p, kit.Dirs8) {
				switch g.At(q) {
				case '|':
					tree++
				case '#':
					yard++
				}
			}
			switch {
			case v == '.' && tree >= 3:
				v = '|'
			case v == '|' && yard >= 3:
				v = '#'
			case v == '#' && (yard == 0 || tree == 0):
				v = '.'
			}
			n.Set(p, v)
		})
		return string(n.Cells)
	}
	value := func(s string) int { return strings.Count(s, "|") * strings.Count(s, "#") }
	start := string(g0.Cells)
	kit.P1(value(kit.Iterate(start, step, 10)))
	kit.P2(value(kit.Iterate(start, step, 1_000_000_000)))
}
