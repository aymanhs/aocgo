package kit

import (
	"fmt"
	"strings"
)

type Point struct{ X, Y int }

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

var (
	Dirs4 = []Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	Dirs8 = []Point{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
)

type Grid[T any] struct {
	W, H  int
	Cells []T // row-major
	Out   T   // what At returns outside the grid (zero value unless set, e.g. g.Out = '#')
}

func NewGrid[T any](w, h int) *Grid[T] { return &Grid[T]{W: w, H: h, Cells: make([]T, w*h)} }

// ParseGrid builds a grid from text lines, mapping each rune with f.
func ParseGrid[T any](text string, f func(r rune) T) *Grid[T] {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	g := NewGrid[T](len([]rune(lines[0])), len(lines))
	for y, l := range lines {
		for x, r := range []rune(strings.TrimRight(l, "\r")) {
			g.Cells[y*g.W+x] = f(r)
		}
	}
	return g
}

// InputGrid reads the input as a grid, mapping each character with f, e.g.
//
//	kit.InputGrid(func(r rune) bool { return r == '#' })
func InputGrid[T any](f func(r rune) T) *Grid[T] { return ParseGrid(Input(), f) }

// Runes reads the input as a grid of characters.
func Runes() *Grid[rune] { return InputGrid(func(r rune) rune { return r }) }

// Digits reads the input as a grid of single digits.
func Digits() *Grid[int] { return InputGrid(func(r rune) int { return int(r - '0') }) }

func (g *Grid[T]) In(p Point) bool { return p.X >= 0 && p.Y >= 0 && p.X < g.W && p.Y < g.H }

// At returns the cell, or g.Out when p is outside the grid.
func (g *Grid[T]) At(p Point) T {
	if !g.In(p) {
		return g.Out
	}
	return g.Cells[p.Y*g.W+p.X]
}

// Wrap is At on an infinitely tiled grid.
func (g *Grid[T]) Wrap(p Point) T {
	return g.Cells[((p.Y%g.H+g.H)%g.H)*g.W+((p.X%g.W)+g.W)%g.W]
}

// Set panics when p is outside the grid.
func (g *Grid[T]) Set(p Point, v T) {
	if !g.In(p) {
		panic(fmt.Sprintf("kit: Set(%d,%d) outside %dx%d grid", p.X, p.Y, g.W, g.H))
	}
	g.Cells[p.Y*g.W+p.X] = v
}

// Get returns the cell and whether p is in bounds (zero value if not).
func (g *Grid[T]) Get(p Point) (v T, ok bool) {
	if !g.In(p) {
		return v, false
	}
	return g.Cells[p.Y*g.W+p.X], true
}

// Find returns the first point whose cell satisfies pred; it panics if there is none.
func (g *Grid[T]) Find(pred func(T) bool) Point {
	for i, v := range g.Cells {
		if pred(v) {
			return Point{i % g.W, i / g.W}
		}
	}
	panic("kit: Find: no matching cell")
}

// FindAll returns every point whose cell satisfies pred, in row-major order.
func (g *Grid[T]) FindAll(pred func(T) bool) []Point {
	var out []Point
	for i, v := range g.Cells {
		if pred(v) {
			out = append(out, Point{i % g.W, i / g.W})
		}
	}
	return out
}

// Is returns a predicate matching v, for Find/FindAll: g.Find(kit.Is('S')).
func Is[T comparable](v T) func(T) bool { return func(x T) bool { return x == v } }

// Each visits every cell in row-major order.
func (g *Grid[T]) Each(f func(p Point, v T)) {
	for i, v := range g.Cells {
		f(Point{i % g.W, i / g.W}, v)
	}
}

// Neighbors returns the in-bounds points around p for the given directions (Dirs4 / Dirs8).
func (g *Grid[T]) Neighbors(p Point, dirs []Point) []Point {
	out := make([]Point, 0, len(dirs))
	for _, d := range dirs {
		if q := p.Add(d); g.In(q) {
			out = append(out, q)
		}
	}
	return out
}
