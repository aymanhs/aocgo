package main

import (
	"strings"
	"unicode"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	dirs := sec[0][0]
	nodes := map[string][2]string{}
	for _, l := range sec[1] {
		f := strings.FieldsFunc(l, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		nodes[f[0]] = [2]string{f[1], f[2]}
	}
	// steps from start until an end node; each ghost loops with that same period
	steps := func(start string, end func(string) bool) int {
		n := 0
		for p := start; !end(p); n++ {
			p = nodes[p][map[byte]int{'L': 0, 'R': 1}[dirs[n%len(dirs)]]]
		}
		return n
	}
	kit.P1(steps("AAA", func(s string) bool { return s == "ZZZ" }))
	l := 1
	for k := range nodes {
		if strings.HasSuffix(k, "A") {
			l = kit.LCM(l, steps(k, func(s string) bool { return strings.HasSuffix(s, "Z") }))
		}
	}
	kit.P2(l)
}
