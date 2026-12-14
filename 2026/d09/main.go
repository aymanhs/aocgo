package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

// shapes by bit: | - F 7 L J ; directions: 0 up, 1 right, 2 down, 3 left
const shapes = "|-F7LJ"

var conn = [6]int{1<<0 | 1<<2, 1<<1 | 1<<3, 1<<2 | 1<<1, 1<<2 | 1<<3, 1<<0 | 1<<1, 1<<0 | 1<<3}
var cost = [6]int{2, 3, 5, 7, 11, 13}
var dirs = []kit.Point{{Y: -1}, {X: 1}, {Y: 1}, {X: -1}}

// board: bitset of still-possible shapes per tile; 0 means obstruction
type board struct {
	g    *kit.Grid[uint8]
	wall *kit.Grid[bool]
}

func (b board) clone() board {
	return board{b.g.Copy(), b.wall}
}

// propagate removes shapes that cannot agree with a neighbour about a shared edge,
// revisiting only the neighbours of tiles that changed (seeds are the first tiles to
// look at; nil means every tile); it reports false on a contradiction
func (b board) propagate(seeds []kit.Point) bool {
	if seeds == nil {
		for y := 0; y < b.g.H; y++ {
			for x := 0; x < b.g.W; x++ {
				seeds = append(seeds, kit.Point{X: x, Y: y})
			}
		}
	}
	queued := map[kit.Point]bool{}
	stack := append([]kit.Point(nil), seeds...)
	for _, p := range stack {
		queued[p] = true
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		queued[p] = false
		if !b.g.In(p) || b.wall.At(p) {
			continue
		}
		c := b.g.At(p)
		n := c
		for d, dir := range dirs {
			q := p.Add(dir)
			back := (d + 2) % 4
			canConn, canNot := false, !b.g.In(q) || b.wall.At(q)
			if b.g.In(q) && !b.wall.At(q) {
				for s := 0; s < 6; s++ {
					if b.g.At(q)>>s&1 == 1 {
						if conn[s]>>back&1 == 1 {
							canConn = true
						} else {
							canNot = true
						}
					}
				}
			}
			for s := 0; s < 6; s++ {
				if has := conn[s]>>d&1 == 1; (has && !canConn) || (!has && !canNot) {
					n &^= 1 << s
				}
			}
		}
		if n == 0 {
			return false
		}
		if n != c {
			b.g.Set(p, n)
			for _, q := range p.Neighbors4() {
				if b.g.In(q) && !queued[q] {
					queued[q] = true
					stack = append(stack, q)
				}
			}
		}
	}
	return true
}

func single(c uint8) (int, bool) {
	for s := 0; s < 6; s++ {
		if c == 1<<s {
			return s, true
		}
	}
	return 0, false
}

// loops: lengths of the closed loops among decided tiles (a decided tile joins its
// neighbour only when both decided shapes meet)
func (b board) loops() (lens []int, decided int) {
	seen := map[kit.Point]bool{}
	for y := 0; y < b.g.H; y++ {
		for x := 0; x < b.g.W; x++ {
			p := kit.Point{X: x, Y: y}
			if _, ok := single(b.g.At(p)); ok && !b.wall.At(p) {
				decided++
			}
			if seen[p] || b.wall.At(p) {
				continue
			}
			s, ok := single(b.g.At(p))
			if !ok {
				continue
			}
			// walk along the loop, if it is closed
			start, cur, from, n, closed := p, p, -1, 0, true
			for {
				seen[cur] = true
				n++
				sh, _ := single(b.g.At(cur))
				_ = s
				moved := false
				for d := 0; d < 4; d++ {
					if conn[sh]>>d&1 == 0 || d == from {
						continue
					}
					nx := cur.Add(dirs[d])
					ns, ok := single(b.g.At(nx))
					if !ok || conn[ns]>>((d+2)%4)&1 == 0 {
						closed = false
					}
					cur, from, moved = nx, (d+2)%4, true
					break
				}
				if !moved || !closed || cur == start {
					break
				}
			}
			if closed && cur == start {
				lens = append(lens, n)
			}
		}
	}
	return
}

func main() {
	kit.Init()
	defer kit.Done()

	text := kit.Lines()
	h, w := len(text), len(text[0])
	b := board{kit.NewGrid[uint8](w, h), kit.NewGrid[bool](w, h)}
	for y, l := range text {
		for x, c := range l {
			p := kit.Point{X: x, Y: y}
			switch i := strings.IndexRune(shapes, c); {
			case c == '#':
				b.wall.Set(p, true)
			case i >= 0:
				b.g.Set(p, 1<<i)
			default:
				b.g.Set(p, 0x3f)
			}
		}
	}
	tiles := w * h
	for _, c := range b.wall.Cells {
		if c {
			tiles--
		}
	}
	price := func(b board) int {
		t := 0
		b.g.Each(func(p kit.Point, c uint8) {
			if s, ok := single(c); ok && !b.wall.At(p) {
				t += cost[s] * (1 + p.Y + 1000*p.X)
			}
		})
		return t
	}
	if !b.propagate(nil) {
		panic("inconsistent board")
	}
	kit.P1(price(b))

	// guess a shape for an undecided tile, propagate, and drop any guess that closes a small loop
	var solve func(b board) (board, bool)
	solve = func(b board) (board, bool) {
		lens, decided := b.loops()
		for _, n := range lens {
			if n != tiles {
				return b, false
			}
		}
		if decided == tiles {
			return b, len(lens) == 1
		}
		var pick kit.Point
		best := 7
		b.g.Each(func(p kit.Point, c uint8) {
			if _, ok := single(c); !ok && !b.wall.At(p) {
				n := 0
				for s := 0; s < 6; s++ {
					n += int(c >> s & 1)
				}
				if n < best {
					best, pick = n, p
				}
			}
		})
		for s := 0; s < 6; s++ {
			if b.g.At(pick)>>s&1 == 0 {
				continue
			}
			t := b.clone()
			t.g.Set(pick, 1<<s)
			if t.propagate(pick.Neighbors4()) {
				if r, ok := solve(t); ok {
					return r, true
				}
			}
		}
		return b, false
	}
	r, ok := solve(b)
	if !ok {
		panic("no single loop")
	}
	kit.P2(price(r))
}
