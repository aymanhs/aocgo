package main

import "aymanhs/aocgo/kit"

// part 1 state: 25 bits, bit y*5+x
func step1(s int) int {
	bug := func(x, y int) int {
		if x < 0 || y < 0 || x > 4 || y > 4 {
			return 0
		}
		return s >> (y*5 + x) & 1
	}
	n := 0
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			c := bug(x+1, y) + bug(x-1, y) + bug(x, y+1) + bug(x, y-1)
			if b := bug(x, y); (b == 1 && c == 1) || (b == 0 && (c == 1 || c == 2)) {
				n |= 1 << (y*5 + x)
			}
		}
	}
	return n
}

type cell struct{ L, X, Y int }

// neighbours in the recursive grid; the centre (2,2) is the inner level
func adj(c cell) []cell {
	var out []cell
	for _, d := range kit.Dirs4 {
		x, y := c.X+d.X, c.Y+d.Y
		switch {
		case x < 0:
			out = append(out, cell{c.L - 1, 1, 2})
		case x > 4:
			out = append(out, cell{c.L - 1, 3, 2})
		case y < 0:
			out = append(out, cell{c.L - 1, 2, 1})
		case y > 4:
			out = append(out, cell{c.L - 1, 2, 3})
		case x == 2 && y == 2:
			for i := 0; i < 5; i++ {
				switch {
				case d.X == 1:
					out = append(out, cell{c.L + 1, 0, i})
				case d.X == -1:
					out = append(out, cell{c.L + 1, 4, i})
				case d.Y == 1:
					out = append(out, cell{c.L + 1, i, 0})
				default:
					out = append(out, cell{c.L + 1, i, 4})
				}
			}
		default:
			out = append(out, cell{c.L, x, y})
		}
	}
	return out
}

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	s := 0
	bugs := map[cell]bool{}
	g.Each(func(p kit.Point, r rune) {
		if r == '#' {
			s |= 1 << (p.Y*5 + p.X)
			bugs[cell{0, p.X, p.Y}] = true
		}
	})
	mu, lam := kit.Cycle(s, step1)
	kit.P1(kit.Iterate(s, step1, mu+lam))

	for m := 0; m < 200; m++ {
		cnt := map[cell]int{}
		for c := range bugs {
			for _, n := range adj(c) {
				cnt[n]++
			}
		}
		nb := map[cell]bool{}
		for c, n := range cnt {
			if n == 1 || (n == 2 && !bugs[c]) {
				nb[c] = true
			}
		}
		bugs = nb
	}
	kit.P2(len(bugs))
}
