package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	towels := strings.Split(sec[0][0], ", ")
	ways := kit.Memo(func(self func(string) int, d string) int {
		if d == "" {
			return 1
		}
		t := 0
		for _, w := range towels {
			if strings.HasPrefix(d, w) {
				t += self(d[len(w):])
			}
		}
		return t
	})
	var p1, p2 int
	for _, d := range sec[1] {
		w := ways(d)
		if w > 0 {
			p1++
		}
		p2 += w
	}
	kit.P1(p1)
	kit.P2(p2)
}
