package main

import "aymanhs/aocgo/kit"

type state struct{ P, S [2]int } // positions (0-9), scores; player 0 is about to roll

func main() {
	kit.Init()
	defer kit.Done()

	in := kit.IntLines()
	pos := [2]int{in[0][1] - 1, in[1][1] - 1}

	var score [2]int
	p, die, rolls := pos, 0, 0
	for t := 0; ; t = 1 - t {
		for i := 0; i < 3; i++ {
			die = die%100 + 1
			p[t] += die
		}
		rolls += 3
		p[t] %= 10
		score[t] += p[t] + 1
		if score[t] >= 1000 {
			kit.P1(score[1-t] * rolls)
			break
		}
	}

	// universes won by [mover, other]; the state is always from the mover's view
	wins := kit.Memo(func(self func(state) [2]int, s state) [2]int {
		var w [2]int
		for a := 1; a <= 3; a++ {
			for b := 1; b <= 3; b++ {
				for c := 1; c <= 3; c++ {
					np := (s.P[0] + a + b + c) % 10
					ns := s.S[0] + np + 1
					if ns >= 21 {
						w[0]++
						continue
					}
					r := self(state{[2]int{s.P[1], np}, [2]int{s.S[1], ns}})
					w[0] += r[1]
					w[1] += r[0]
				}
			}
		}
		return w
	})
	w := wins(state{pos, [2]int{}})
	kit.P2(max(w[0], w[1]))
}
