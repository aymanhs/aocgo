package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

type box [3]kit.Span

func (b box) vol() int { return b[0].Len() * b[1].Len() * b[2].Len() }

func (b box) intersect(o box) (r box, ok bool) {
	for i := range b {
		s, ok := b[i].Intersect(o[i])
		if !ok {
			return r, false
		}
		r[i] = s
	}
	return r, true
}

type signed struct {
	b box
	s int
}

type step struct {
	on bool
	b  box
}

// lit counts lit cubes: keep boxes with +1/-1 signs so overlaps cancel
func lit(steps []step) int {
	var cur []signed
	for _, st := range steps {
		next := append([]signed(nil), cur...)
		for _, c := range cur {
			if i, ok := c.b.intersect(st.b); ok {
				next = append(next, signed{i, -c.s})
			}
		}
		if st.on {
			next = append(next, signed{st.b, 1})
		}
		cur = next
	}
	t := 0
	for _, c := range cur {
		t += c.s * c.b.vol()
	}
	return t
}

func main() {
	kit.Init()
	defer kit.Done()

	var steps, init []step
	region := box{{Lo: -50, Hi: 50}, {Lo: -50, Hi: 50}, {Lo: -50, Hi: 50}}
	for _, l := range kit.Lines() {
		n := kit.Ints(l)
		st := step{strings.HasPrefix(l, "on"), box{{Lo: n[0], Hi: n[1]}, {Lo: n[2], Hi: n[3]}, {Lo: n[4], Hi: n[5]}}}
		steps = append(steps, st)
		if b, ok := st.b.intersect(region); ok {
			init = append(init, step{st.on, b})
		}
	}
	kit.P1(lit(init))
	kit.P2(lit(steps))
}
