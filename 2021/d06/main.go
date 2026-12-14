package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	var c [9]int
	for _, n := range kit.Ints(kit.Input()) {
		c[n]++
	}
	run := func(days int) int {
		for ; days > 0; days-- {
			c = [9]int{c[1], c[2], c[3], c[4], c[5], c[6], c[7] + c[0], c[8], c[0]}
		}
		t := 0
		for _, v := range c {
			t += v
		}
		return t
	}
	kit.P1(run(80))
	kit.P2(run(256 - 80))
}
