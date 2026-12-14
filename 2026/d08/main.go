package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	l := kit.Lines()
	seed := strings.TrimPrefix(l[0], "Seed: ")
	start, length := kit.Ints(l[1])[0], kit.Ints(l[2])[0]
	n0 := len(seed)

	// the string after step n has n0 + n(n+1)/2 letters; step n copies the n letters at
	// n-1.. in reverse, so a letter far out is a reflection of one much nearer the start
	at := func(i int) byte {
		for i >= n0 {
			// the step that produced position i
			n := 0
			for k := (kit.ISqrt(8*(i-n0+1)) - 1) / 2; ; k++ {
				if n0+k*(k+1)/2 > i {
					n = k
					break
				}
			}
			before := n0 + n*(n-1)/2
			i = (n - 1) + (n - 1) - (i - before)
		}
		return seed[i]
	}
	pass := func(from int) string {
		b := make([]byte, length)
		for i := range b {
			b[i] = at(from + i - 1)
		}
		return string(b)
	}
	kit.P1(pass(start))
	kit.P2(pass(start + 100_000_000_000_000))
}
