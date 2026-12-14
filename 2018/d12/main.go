package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

// state: trimmed pattern of plants; Off is the pot number of its first char
type state struct {
	Pat string
	Off int
}

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	init := strings.TrimPrefix(sec[0][0], "initial state: ")
	rules := map[string]byte{}
	for _, l := range sec[1] {
		rules[l[:5]] = l[9]
	}
	norm := func(pat string, off int) state {
		t := strings.TrimLeft(pat, ".")
		off += len(pat) - len(t)
		return state{strings.TrimRight(t, "."), off}
	}
	step := func(s state) state {
		p := "...." + s.Pat + "...."
		out := make([]byte, len(p)-4)
		for i := range out {
			r, ok := rules[p[i:i+5]]
			if !ok {
				r = '.'
			}
			out[i] = r
		}
		return norm(string(out), s.Off-2)
	}
	sum := func(s state) int {
		t := 0
		for i, c := range s.Pat {
			if c == '#' {
				t += s.Off + i
			}
		}
		return t
	}
	run := func(n int) int {
		s := norm(init, 0)
		hist := []state{s}
		seen := map[string]int{s.Pat: 0}
		for i := 1; i <= n; i++ {
			s = step(s)
			if j, ok := seen[s.Pat]; ok {
				// same shape: it just slides by d every L generations
				L, d := i-j, s.Off-hist[j].Off
				k := (n - i) / L
				s.Off += k * d
				for r := (n - i) % L; r > 0; r-- {
					s = step(s)
				}
				return sum(s)
			}
			seen[s.Pat] = i
			hist = append(hist, s)
		}
		return sum(s)
	}
	kit.P1(run(20))
	kit.P2(run(50_000_000_000))
}
