package main

import (
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	var fresh []kit.Span
	for _, l := range sec[0] {
		a, b, _ := strings.Cut(l, "-")
		lo, _ := strconv.Atoi(a)
		hi, _ := strconv.Atoi(b)
		fresh = append(fresh, kit.Span{Lo: lo, Hi: hi})
	}
	m := kit.MergeSpans(fresh)
	n := 0
	for _, l := range sec[1] {
		id, _ := strconv.Atoi(l)
		for _, s := range m {
			if s.Has(id) {
				n++
				break
			}
		}
	}
	kit.P1(n)
	t := 0
	for _, s := range m {
		t += s.Len()
	}
	kit.P2(t)
}
