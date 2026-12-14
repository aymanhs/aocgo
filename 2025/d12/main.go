package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

// Real inputs are decided by two cheap tests (the example's tight third region is not):
// every present fits in its own 3x3 block, or the shapes' cells exceed the area.
func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	var cells []int
	for _, s := range sec[:len(sec)-1] {
		cells = append(cells, strings.Count(strings.Join(s[1:], ""), "#"))
	}
	fit := 0
	for _, l := range sec[len(sec)-1] {
		n := kit.Ints(l)
		w, h, counts := n[0], n[1], n[2:]
		presents, area := 0, 0
		for i, c := range counts {
			presents += c
			area += c * cells[i]
		}
		switch {
		case presents <= w/3*(h/3):
			fit++
		case area <= w*h:
			panic("undecided region " + l)
		}
	}
	kit.P1(fit)
}
