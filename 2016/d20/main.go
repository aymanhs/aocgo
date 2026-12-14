package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	var blocked []kit.Span
	for _, l := range kit.Lines() {
		var s kit.Span
		kit.Scan(l, "%d-%d", &s.Lo, &s.Hi)
		blocked = append(blocked, s)
	}
	m := kit.MergeSpans(blocked)
	if m[0].Lo == 0 {
		kit.P1(m[0].Hi + 1)
	} else {
		kit.P1(0)
	}
	const max = 4294967295
	free := max + 1
	for _, s := range m {
		free -= s.Len()
	}
	kit.P2(free)
}
