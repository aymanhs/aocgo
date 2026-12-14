package main

import (
	"math"
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

type vec [3]int

func (a vec) neg() vec      { return vec{-a[0], -a[1], -a[2]} }
func (a vec) dot(b vec) int { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a vec) add(b vec) vec { return vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec) mul(k int) vec { return vec{a[0] * k, a[1] * k, a[2] * k} }

// a cube face: its block in the net, and where its normal / right / down point in 3D
type face struct {
	B       kit.Point
	N, R, D vec
}

// pos: global cell and facing (0 right, 1 down, 2 left, 3 up)
type pos struct {
	P kit.Point
	F int
}

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	rows := sec[0]
	h, w := len(rows), 0
	cells := 0
	for _, r := range rows {
		w = max(w, len(r))
		cells += len(r) - strings.Count(r, " ")
	}
	at := func(p kit.Point) byte {
		if p.Y < 0 || p.Y >= h || p.X < 0 || p.X >= len(rows[p.Y]) {
			return ' '
		}
		return rows[p.Y][p.X]
	}
	s := int(math.Round(math.Sqrt(float64(cells / 6))))

	// fold the net: walk block to block, rotating the frame over each shared edge
	faces := map[kit.Point]*face{}
	var fold func(f *face)
	fold = func(f *face) {
		faces[f.B] = f
		for d, dir := range kit.Dirs4 {
			b := f.B.Add(dir)
			if faces[b] != nil || at(kit.Point{X: b.X * s, Y: b.Y * s}) == ' ' {
				continue
			}
			g := &face{B: b}
			switch d {
			case 0:
				g.N, g.R, g.D = f.R, f.N.neg(), f.D
			case 1:
				g.N, g.R, g.D = f.D, f.R, f.N.neg()
			case 2:
				g.N, g.R, g.D = f.R.neg(), f.N, f.D
			case 3:
				g.N, g.R, g.D = f.D.neg(), f.R, f.N
			}
			fold(g)
		}
	}
	var first kit.Point
	for at(kit.Point{X: first.X * s}) == ' ' {
		first.X++
	}
	fold(&face{B: first, N: vec{0, 0, 1}, R: vec{1, 0, 0}, D: vec{0, 1, 0}})

	// wrap as on a flat map
	flat := func(p pos) pos {
		d := kit.Dirs4[p.F]
		q := p.P
		for at(q.Add(kit.Point{X: -d.X, Y: -d.Y})) != ' ' {
			q = q.Add(kit.Point{X: -d.X, Y: -d.Y})
		}
		return pos{q, p.F}
	}
	// wrap over a cube edge using doubled 3D coordinates of the cell centre
	cube := func(p pos) pos {
		f := faces[kit.Point{X: p.P.X / s, Y: p.P.Y / s}]
		u, v := p.P.X%s, p.P.Y%s
		c := f.N.mul(s).add(f.R.mul(2*u - (s - 1))).add(f.D.mul(2*v - (s - 1)))
		dir := []vec{f.R, f.D, f.R.neg(), f.D.neg()}[p.F]
		c = c.add(dir).add(f.N.neg())
		var g *face
		for _, x := range faces {
			if x.N == dir {
				g = x
			}
		}
		head := f.N.neg()
		nf := 0
		for i, v := range []vec{g.R, g.D, g.R.neg(), g.D.neg()} {
			if v == head {
				nf = i
			}
		}
		return pos{kit.Point{X: g.B.X*s + (c.dot(g.R)+s-1)/2, Y: g.B.Y*s + (c.dot(g.D)+s-1)/2}, nf}
	}

	path := sec[1][0]
	solve := func(wrap func(pos) pos) int {
		p := pos{P: kit.Point{X: first.X * s}}
		for i := 0; i < len(path); {
			if path[i] == 'L' || path[i] == 'R' {
				if path[i] == 'R' {
					p.F = (p.F + 1) % 4
				} else {
					p.F = (p.F + 3) % 4
				}
				i++
				continue
			}
			j := i
			for j < len(path) && path[j] >= '0' && path[j] <= '9' {
				j++
			}
			n, _ := strconv.Atoi(path[i:j])
			i = j
			for ; n > 0; n-- {
				q := pos{p.P.Add(kit.Dirs4[p.F]), p.F}
				if at(q.P) == ' ' {
					q = wrap(p)
				}
				if at(q.P) == '#' {
					break
				}
				p = q
			}
		}
		return 1000*(p.P.Y+1) + 4*(p.P.X+1) + p.F
	}
	kit.P1(solve(flat))
	kit.P2(solve(cube))
}
