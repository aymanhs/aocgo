package main

import (
	"fmt"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	serial := kit.Ints(kit.Input())[0]
	const n = 300
	// summed-area table, 1-based: sat[y][x] = sum of cells (1..x, 1..y)
	var sat [n + 1][n + 1]int
	for y := 1; y <= n; y++ {
		for x := 1; x <= n; x++ {
			id := x + 10
			p := (id*y+serial)*id/100%10 - 5
			sat[y][x] = p + sat[y-1][x] + sat[y][x-1] - sat[y-1][x-1]
		}
	}
	best := func(sizes ...int) string {
		bv, out := -1<<62, ""
		for _, s := range sizes {
			for y := s; y <= n; y++ {
				for x := s; x <= n; x++ {
					if v := sat[y][x] - sat[y-s][x] - sat[y][x-s] + sat[y-s][x-s]; v > bv {
						bv, out = v, fmt.Sprintf("%d,%d,%d", x-s+1, y-s+1, s)
					}
				}
			}
		}
		return out
	}
	r := best(3)
	kit.P1(r[:len(r)-2])
	sizes := make([]int, n)
	for i := range sizes {
		sizes[i] = i + 1
	}
	kit.P2(best(sizes...))
}
