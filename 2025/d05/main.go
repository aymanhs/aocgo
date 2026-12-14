package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	var fresh []kit.Span
	for _, l := range sec[0] {
		var s kit.Span
		kit.Scan(l, "%d-%d", &s.Lo, &s.Hi)
		fresh = append(fresh, s)
	}
	m := kit.MergeSpans(fresh)
	n := 0
	for _, l := range sec[1] {
		id := kit.Ints(l)[0]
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
