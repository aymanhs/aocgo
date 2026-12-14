package main

import (
	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	tpl := sec[0][0]
	ins := map[string]byte{}
	for _, l := range sec[1] {
		ins[l[:2]] = l[6]
	}
	pairs := map[string]int{}
	for i := 0; i+1 < len(tpl); i++ {
		pairs[tpl[i:i+2]]++
	}
	run := func(steps int) int {
		for ; steps > 0; steps-- {
			n := map[string]int{}
			for p, c := range pairs {
				if m, ok := ins[p]; ok {
					n[string([]byte{p[0], m})] += c
					n[string([]byte{m, p[1]})] += c
				} else {
					n[p] += c
				}
			}
			pairs = n
		}
		// every letter is the first of one pair, except the template's last
		cnt := map[byte]int{tpl[len(tpl)-1]: 1}
		for p, c := range pairs {
			cnt[p[0]] += c
		}
		lo, hi := 1<<62, 0
		for _, c := range cnt {
			lo, hi = min(lo, c), max(hi, c)
		}
		return hi - lo
	}
	kit.P1(run(10))
	kit.P2(run(30))
}
