package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	pts := kit.IntLines()
	type pair struct{ a, b, d int }
	var pairs []pair
	for i := range pts {
		for j := i + 1; j < len(pts); j++ {
			d := 0
			for k := 0; k < 3; k++ {
				d += (pts[i][k] - pts[j][k]) * (pts[i][k] - pts[j][k])
			}
			pairs = append(pairs, pair{i, j, d})
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].d < pairs[j].d })

	root := make([]int, len(pts))
	size := make([]int, len(pts))
	for i := range root {
		root[i], size[i] = i, 1
	}
	var find func(int) int
	find = func(x int) int {
		if root[x] != x {
			root[x] = find(root[x])
		}
		return root[x]
	}
	groups := len(pts)
	for n, p := range pairs {
		if n == 1000 {
			var s []int
			for i := range root {
				if find(i) == i {
					s = append(s, size[i])
				}
			}
			sort.Sort(sort.Reverse(sort.IntSlice(s)))
			kit.P1(s[0] * s[1] * s[2])
		}
		a, b := find(p.a), find(p.b)
		if a == b {
			continue
		}
		root[a] = b
		size[b] += size[a]
		if groups--; groups == 1 {
			kit.P2(pts[p.a][0] * pts[p.b][0])
			return
		}
	}
}
