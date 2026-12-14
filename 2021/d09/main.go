package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Digits()
	g.Out = 9
	risk := 0
	var sizes []int
	for _, p := range g.FindAll(func(int) bool { return true }) {
		low := true
		for _, q := range p.Neighbors4() {
			low = low && g.At(q) > g.At(p)
		}
		if low {
			risk += 1 + g.At(p)
			sizes = append(sizes, len(g.Reach(p, func(h int) bool { return h != 9 }, -1)))
		}
	}
	kit.P1(risk)
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	kit.P2(sizes[0] * sizes[1] * sizes[2])
}
