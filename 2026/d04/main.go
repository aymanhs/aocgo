package main

import "aymanhs/aocgo/kit"

// shortest repeating pattern whose cycle agrees with every known colour: the
// smallest period p where no residue class mod p holds two different colours
func period(s string) int {
	for p := 1; p < len(s); p++ {
		pat := make([]byte, p)
		ok := true
		for i := 0; i < len(s) && ok; i++ {
			if s[i] == '?' {
				continue
			}
			if r := i % p; pat[r] == 0 {
				pat[r] = s[i]
			} else if pat[r] != s[i] {
				ok = false
			}
		}
		if ok {
			return p
		}
	}
	return len(s)
}

func main() {
	kit.Init()
	defer kit.Done()

	lines := kit.Lines()
	total, all := 0, ""
	for _, l := range lines {
		total += period(l)
		all += l
	}
	kit.P1(total)
	kit.P2(period(all))
}
