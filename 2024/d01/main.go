package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	var a, b []int
	count := map[int]int{}
	for _, l := range kit.IntLines() {
		a, b = append(a, l[0]), append(b, l[1])
		count[l[1]]++
	}
	sort.Ints(a)
	sort.Ints(b)
	d, s := 0, 0
	for i := range a {
		d += kit.Abs(a[i] - b[i])
		s += a[i] * count[a[i]]
	}
	kit.P1(d)
	kit.P2(s)
}
