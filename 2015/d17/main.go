package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	const total = 150
	// ways[k][s]: ways to pick k containers summing to s
	n := len(kit.Lines())
	ways := make([][]int, n+1)
	for k := range ways {
		ways[k] = make([]int, total+1)
	}
	ways[0][0] = 1
	for _, l := range kit.IntLines() {
		for k := n - 1; k >= 0; k-- {
			for s := total - l[0]; s >= 0; s-- {
				ways[k+1][s+l[0]] += ways[k][s]
			}
		}
	}
	all := 0
	for k := range ways {
		all += ways[k][total]
	}
	kit.P1(all)
	for k := range ways {
		if ways[k][total] > 0 {
			kit.P2(ways[k][total])
			break
		}
	}
}
