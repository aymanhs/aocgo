package main

import (
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

type rule struct {
	cat  int // index into xmas; -1 = unconditional
	gt   bool
	n    int
	dest string
}

type part [4]kit.Span

func (p part) combos() int {
	t := 1
	for _, s := range p {
		t *= s.Len()
	}
	return t
}

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	flows := map[string][]rule{}
	for _, l := range sec[0] {
		name, body, _ := strings.Cut(strings.TrimSuffix(l, "}"), "{")
		for _, r := range strings.Split(body, ",") {
			cond, dest, found := strings.Cut(r, ":")
			if !found {
				flows[name] = append(flows[name], rule{-1, false, 0, r})
				continue
			}
			n, _ := strconv.Atoi(cond[2:])
			flows[name] = append(flows[name], rule{strings.IndexByte("xmas", cond[0]), cond[1] == '>', n, dest})
		}
	}
	// accepted counts, via a range box split on every comparison
	var accepted func(name string, p part) int
	accepted = func(name string, p part) int {
		switch name {
		case "A":
			return p.combos()
		case "R":
			return 0
		}
		t := 0
		for _, r := range flows[name] {
			if r.cat < 0 {
				return t + accepted(r.dest, p)
			}
			match := kit.Span{Lo: 1, Hi: r.n - 1}
			if r.gt {
				match = kit.Span{Lo: r.n + 1, Hi: 4000}
			}
			if in, ok := p[r.cat].Intersect(match); ok {
				q := p
				q[r.cat] = in
				t += accepted(r.dest, q)
			}
			rest := p[r.cat].Sub(match)
			if len(rest) == 0 {
				return t
			}
			p[r.cat] = rest[0]
		}
		return t
	}
	sp := func(lo, hi int) kit.Span { return kit.Span{Lo: lo, Hi: hi} }
	all := part{sp(1, 4000), sp(1, 4000), sp(1, 4000), sp(1, 4000)}
	t := 0
	for _, l := range sec[1] {
		v := kit.Ints(l)
		p := part{sp(v[0], v[0]), sp(v[1], v[1]), sp(v[2], v[2]), sp(v[3], v[3])}
		if accepted("in", p) == 1 {
			t += v[0] + v[1] + v[2] + v[3]
		}
	}
	kit.P1(t)
	kit.P2(accepted("in", all))
}
