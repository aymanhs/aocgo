package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	lines := kit.Lines()
	beams := make([]int, len(lines[0])) // beams[x] = timelines currently at column x
	beams[strings.IndexByte(lines[0], 'S')] = 1
	splits := 0
	for _, l := range lines[1:] {
		for x, c := range l {
			if c == '^' && beams[x] > 0 {
				splits++
				beams[x-1] += beams[x]
				beams[x+1] += beams[x]
				beams[x] = 0
			}
		}
	}
	total := 0
	for _, n := range beams {
		total += n
	}
	kit.P1(splits)
	kit.P2(total)
}
