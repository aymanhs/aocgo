package main

import (
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	var ranges []kit.Span
	hi := 0
	for _, f := range strings.Split(kit.Input(), ",") {
		a, b, _ := strings.Cut(f, "-")
		lo, _ := strconv.Atoi(a)
		h, _ := strconv.Atoi(b)
		ranges = append(ranges, kit.Span{Lo: lo, Hi: h})
		hi = max(hi, h)
	}
	in := func(v int) bool {
		for _, r := range ranges {
			if r.Has(v) {
				return true
			}
		}
		return false
	}
	// generate every "pattern repeated r times" id up to the largest bound
	var p1, p2 int
	seen := map[int]bool{}
	for n := 1; n <= 99999; n++ {
		pow := 10
		for pow <= n {
			pow *= 10
		}
		id := n
		for r := 2; ; r++ {
			id = id*pow + n
			if id > hi {
				break
			}
			if !in(id) {
				continue
			}
			if r == 2 {
				p1 += id
			}
			if !seen[id] {
				seen[id] = true
				p2 += id
			}
		}
	}
	kit.P1(p1)
	kit.P2(p2)
}
