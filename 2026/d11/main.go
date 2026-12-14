package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

// "acc = acc + X" or "acc = X - acc", optionally "if acc < Y" / "if acc > Y"
type ins struct {
	add  bool
	x    int
	cond byte // 0, '<' or '>'
	y    int
}

func main() {
	kit.Init()
	defer kit.Done()

	var prog []ins
	for _, l := range kit.Lines() {
		t := strings.Fields(l)
		in := ins{add: t[2] == "acc"}
		if in.add {
			in.x = kit.Ints(t[4])[0]
		} else {
			in.x = kit.Ints(t[2])[0]
		}
		if len(t) > 5 {
			in.cond, in.y = t[7][0], kit.Ints(t[8])[0]
		}
		prog = append(prog, in)
	}
	holds := func(in ins, v int) bool {
		return in.cond == 0 || (in.cond == '<' && v < in.y) || (in.cond == '>' && v > in.y)
	}
	acc := 2026
	for _, in := range prog {
		if holds(in, acc) {
			if in.add {
				acc += in.x
			} else {
				acc = in.x - acc
			}
		}
	}
	kit.P1(acc)

	// walk backwards from 2026 with the set of values that can still end there:
	// a skipped instruction left acc alone (condition false), a run one is inverted
	// (and its condition must have held beforehand)
	const inf = 1 << 62
	ranges := []kit.Span{{Lo: 2026, Hi: 2026}}
	for i := len(prog) - 1; i >= 0; i-- {
		in := prog[i]
		var next []kit.Span
		for _, r := range ranges {
			if in.cond != 0 {
				skip := kit.Span{Lo: -inf, Hi: inf}
				if in.cond == '<' {
					skip.Lo = in.y
				} else {
					skip.Hi = in.y
				}
				if s, ok := r.Intersect(skip); ok {
					next = append(next, s)
				}
			}
			pre := kit.Span{Lo: r.Lo - in.x, Hi: r.Hi - in.x}
			if !in.add {
				pre = kit.Span{Lo: in.x - r.Hi, Hi: in.x - r.Lo}
			}
			ran := kit.Span{Lo: -inf, Hi: inf}
			switch in.cond {
			case '<':
				ran.Hi = in.y - 1
			case '>':
				ran.Lo = in.y + 1
			}
			if s, ok := pre.Intersect(ran); ok {
				next = append(next, s)
			}
		}
		ranges = kit.MergeSpans(next)
	}
	total := 0
	for _, r := range ranges {
		total += r.Len()
	}
	kit.P2(total)
}
