package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	var s [16]int
	copy(s[:], kit.Ints(kit.Input()))
	mu, lam := kit.Cycle(s, func(s [16]int) [16]int {
		b := 0
		for i, v := range s {
			if v > s[b] {
				b = i
			}
		}
		n := s[b]
		s[b] = 0
		for i := 1; i <= n; i++ {
			s[(b+i)%len(s)]++
		}
		return s
	})
	kit.P1(mu + lam)
	kit.P2(lam)
}
