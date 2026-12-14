package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

type ins func(r *[6]int)

// compile turns "op a b c" into a closure so the hot loop has no string switch
func compile(op string, a, b, c int) ins {
	val := func(imm bool, x int) func(r *[6]int) int {
		if imm {
			return func(*[6]int) int { return x }
		}
		return func(r *[6]int) int { return r[x] }
	}
	// the last letter says whether B is an immediate; gt/eq also vary A
	A, B := val(false, a), val(op[3] == 'i', b)
	switch op {
	case "addr", "addi":
		return func(r *[6]int) { r[c] = A(r) + B(r) }
	case "mulr", "muli":
		return func(r *[6]int) { r[c] = A(r) * B(r) }
	case "banr", "bani":
		return func(r *[6]int) { r[c] = A(r) & B(r) }
	case "borr", "bori":
		return func(r *[6]int) { r[c] = A(r) | B(r) }
	case "setr":
		return func(r *[6]int) { r[c] = A(r) }
	case "seti":
		return func(r *[6]int) { r[c] = a }
	case "gtir", "gtri", "gtrr":
		A, B = val(op[2] == 'i', a), val(op[3] == 'i', b)
		return func(r *[6]int) { r[c] = b2i(A(r) > B(r)) }
	case "eqir", "eqri", "eqrr":
		A, B = val(op[2] == 'i', a), val(op[3] == 'i', b)
		return func(r *[6]int) { r[c] = b2i(A(r) == B(r)) }
	}
	panic(op)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	kit.Init()
	defer kit.Done()

	l := kit.Lines()
	ip := kit.Ints(l[0])[0]
	var prog []ins
	type raw struct {
		op      string
		a, b, c int
	}
	var src []raw
	for _, s := range l[1:] {
		n := kit.Ints(s)
		src = append(src, raw{strings.Fields(s)[0], n[0], n[1], n[2]})
		prog = append(prog, compile(src[len(src)-1].op, n[0], n[1], n[2]))
	}
	// the only read of register 0 is the eqrr that ends the program: the value it
	// compares against is what r0 must hold to halt after the fewest/most steps
	cmp, reg := -1, -1
	for i, in := range src {
		if in.op == "eqrr" && (in.a == 0 || in.b == 0) {
			cmp, reg = i, in.a+in.b
		}
	}
	var r [6]int
	seen := map[int]bool{}
	last := 0
	for r[ip] < len(prog) {
		if r[ip] == cmp {
			v := r[reg]
			if len(seen) == 0 {
				kit.P1(v)
			}
			if seen[v] {
				kit.P2(last)
				return
			}
			seen[v], last = true, v
		}
		prog[r[ip]](&r)
		r[ip]++
	}
}
