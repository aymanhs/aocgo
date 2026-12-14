package main

import "aymanhs/aocgo/kit"

func play(labels []int, n, moves int) []int {
	// next[c] = cup clockwise of c
	next := make([]int, n+1)
	cups := append([]int(nil), labels...)
	for i := len(labels) + 1; i <= n; i++ {
		cups = append(cups, i)
	}
	for i, c := range cups {
		next[c] = cups[(i+1)%n]
	}
	cur := cups[0]
	for ; moves > 0; moves-- {
		a := next[cur]
		b := next[a]
		c := next[b]
		next[cur] = next[c]
		dst := cur
		for {
			dst--
			if dst == 0 {
				dst = n
			}
			if dst != a && dst != b && dst != c {
				break
			}
		}
		next[c] = next[dst]
		next[dst] = a
		cur = next[cur]
	}
	return next
}

func main() {
	kit.Init()
	defer kit.Done()

	var labels []int
	for _, r := range kit.Input() {
		labels = append(labels, int(r-'0'))
	}
	next := play(labels, len(labels), 100)
	s := 0
	for c := next[1]; c != 1; c = next[c] {
		s = s*10 + c
	}
	kit.P1(s)
	next = play(labels, 1_000_000, 10_000_000)
	kit.P2(next[1] * next[next[1]])
}
