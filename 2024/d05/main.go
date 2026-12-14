package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	before := map[[2]int]bool{}
	for _, l := range sec[0] {
		n := kit.Ints(l)
		before[[2]int{n[0], n[1]}] = true
	}
	var p1, p2 int
	for _, l := range sec[1] {
		u := kit.Ints(l)
		less := func(i, j int) bool { return before[[2]int{u[i], u[j]}] }
		if sort.SliceIsSorted(u, less) {
			p1 += u[len(u)/2]
		} else {
			sort.Slice(u, less)
			p2 += u[len(u)/2]
		}
	}
	kit.P1(p1)
	kit.P2(p2)
}
