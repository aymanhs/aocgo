package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	a := []int{0}
	for _, l := range kit.IntLines() {
		a = append(a, l[0])
	}
	sort.Ints(a)
	a = append(a, a[len(a)-1]+3)
	d := map[int]int{}
	for i := 1; i < len(a); i++ {
		d[a[i]-a[i-1]]++
	}
	kit.P1(d[1] * d[3])
	ways := make([]int, len(a))
	ways[0] = 1
	for i := 1; i < len(a); i++ {
		for j := i - 1; j >= 0 && a[i]-a[j] <= 3; j-- {
			ways[i] += ways[j]
		}
	}
	kit.P2(ways[len(a)-1])
}
