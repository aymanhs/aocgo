package main

import (
	"fmt"
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	bytes := kit.IntLines()
	size := 0
	for _, b := range bytes {
		size = max(size, b[0]+1, b[1]+1)
	}
	end := kit.Point{X: size - 1, Y: size - 1}
	// steps to the exit after the first n bytes fell, or -1
	steps := func(n int) int {
		g := kit.NewGrid[bool](size, size)
		for _, b := range bytes[:n] {
			g.Set(kit.Point{X: b[0], Y: b[1]}, true)
		}
		p := g.Path(kit.Point{}, func(p kit.Point) bool { return p == end }, func(wall bool) bool { return !wall })
		return len(p) - 1
	}
	kit.P1(steps(1024))
	first := 1024 + sort.Search(len(bytes)-1024, func(i int) bool { return steps(1025+i) < 0 })
	kit.P2(fmt.Sprintf("%d,%d", bytes[first][0], bytes[first][1]))
}
