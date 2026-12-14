package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	count := map[int]int{}
	for _, l := range kit.IntLines() {
		count[l[0]]++
	}
	ids := make([]int, 0, len(count))
	for id := range count {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return count[ids[i]] > count[ids[j]] })
	p := func(a ...int) int { return a[0] * a[1] * a[2] }
	n := len(ids)
	kit.P1(p(ids[0], ids[1], ids[2]))
	kit.P2(p(ids[n-1], ids[n-2], ids[n-3]))
}
