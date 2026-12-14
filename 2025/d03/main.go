package main

import "aymanhs/aocgo/kit"

// best joltage turning on k batteries: lexicographically largest digit subsequence
func best(bank string, k int) int {
	v, from := 0, 0
	for left := k; left > 0; left-- {
		b := from
		for i := from; i <= len(bank)-left; i++ {
			if bank[i] > bank[b] {
				b = i
			}
		}
		v = v*10 + int(bank[b]-'0')
		from = b + 1
	}
	return v
}

func main() {
	kit.Init()
	defer kit.Done()

	var p1, p2 int
	for _, l := range kit.Lines() {
		p1 += best(l, 2)
		p2 += best(l, 12)
	}
	kit.P1(p1)
	kit.P2(p2)
}
