package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	g := map[string][]string{}
	for _, f := range kit.Fields() {
		g[strings.TrimSuffix(f[0], ":")] = f[1:]
	}

	type state struct {
		node string
		seen int // bit 0: dac, bit 1: fft
	}
	memo := map[state]int{}
	var count func(node string, seen int) int
	count = func(node string, seen int) int {
		switch node {
		case "dac":
			seen |= 1
		case "fft":
			seen |= 2
		case "out":
			if seen == 3 {
				return 1
			}
			return 0
		}
		s := state{node, seen}
		if v, ok := memo[s]; ok {
			return v
		}
		n := 0
		for _, next := range g[node] {
			n += count(next, seen)
		}
		memo[s] = n
		return n
	}

	kit.P1(count("you", 3)) // 3 = pretend both already seen
	kit.P2(count("svr", 0))
}
