package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	var d []int
	for _, l := range kit.IntLines() {
		d = append(d, l[0])
	}
	f := 0
	for _, v := range d {
		f += v
	}
	kit.P1(f)

	f = 0
	seen := map[int]bool{0: true}
	for {
		for _, v := range d {
			f += v
			if seen[f] {
				kit.P2(f)
				return
			}
			seen[f] = true
		}
	}
}
