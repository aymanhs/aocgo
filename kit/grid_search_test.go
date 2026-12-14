package kit

import (
	"slices"
	"testing"
)

func TestGridReachAndPath(t *testing.T) {
	g := ParseGrid("S.#\n..#\n#.E", func(r rune) rune { return r })
	start, end := g.Find(Is('S')), g.Find(Is('E'))
	passable := func(r rune) bool { return r != '#' && r != 'S' }
	dist := g.Reach(start, passable, -1)
	if d, ok := dist[end]; !ok || d != 4 {
		t.Fatalf("Reach end = %d, %t; want 4, true", d, ok)
	}
	path := g.Path(start, Is(end), passable)
	if len(path) != 5 || path[0] != start || path[len(path)-1] != end {
		t.Fatalf("Path = %v", path)
	}
	if _, ok := g.Reach(start, passable, 1)[end]; ok {
		t.Fatal("Reach exceeded depth limit")
	}
	if got := g.Path(start, Is(Point{2, 0}), passable); got != nil {
		t.Fatalf("Path to wall = %v, want nil", got)
	}
	if got := g.Path(start, Is(start), passable); !slices.Equal(got, []Point{start}) {
		t.Fatalf("Path to start = %v", got)
	}
}

func TestGridSearchDirections(t *testing.T) {
	g := ParseGrid(".#\n#.", func(r rune) rune { return r })
	start, end := Point{0, 0}, Point{1, 1}
	passable := func(r rune) bool { return r != '#' }
	if got := g.Path(start, Is(end), passable); got != nil {
		t.Fatalf("four-way path = %v, want nil", got)
	}
	if got := g.Path(start, Is(end), passable, Dirs8); !slices.Equal(got, []Point{start, end}) {
		t.Fatalf("diagonal path = %v", got)
	}
	if got := g.Reach(start, nil, -1)[end]; got != 2 {
		t.Fatalf("Reach without passable filter = %d, want 2", got)
	}
	if got := g.Reach(start, nil, -1, nil); len(got) != 1 {
		t.Fatalf("Reach with no directions = %v", got)
	}
}

func TestGridDijkstra(t *testing.T) {
	g := ParseGrid("199\n1#0\n111", func(r rune) rune { return r })
	start, end := Point{0, 0}, Point{2, 1}
	cost := func(r rune) (int, bool) {
		if r == '#' {
			return 0, false
		}
		return int(r - '0'), true
	}
	dist, last, ok := g.Dijkstra(start, cost, Is(end))
	if !ok || last != end || dist[end] != 4 {
		t.Fatalf("Dijkstra = (%v, %v, %t), want end cost 4", dist, last, ok)
	}
	if _, ok := dist[Point{1, 1}]; ok {
		t.Fatal("wall should not be reached")
	}
	all, _, found := g.Dijkstra(start, cost, nil, Dirs8)
	if found || all[end] != 2 {
		t.Fatalf("diagonal Dijkstra = %v, found %t; want end cost 2", all, found)
	}
}

func TestGridSearchInvalidInput(t *testing.T) {
	g := NewGrid[int](2, 1)
	for _, tt := range []struct {
		name string
		call func()
	}{
		{"outside start", func() { g.Reach(Point{-1, 0}, nil, -1) }},
		{"nil path goal", func() { g.Path(Point{}, nil, nil) }},
		{"nil cost", func() { g.Dijkstra(Point{}, nil, nil) }},
		{"multiple directions", func() { g.Reach(Point{}, nil, -1, Dirs4, Dirs8) }},
		{"negative cost", func() { g.Dijkstra(Point{}, func(int) (int, bool) { return -1, true }, nil) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call()
		})
	}
}

func TestGridDijkstraOverflow(t *testing.T) {
	g := NewGrid[int](3, 1)
	g.Set(Point{1, 0}, int(^uint(0)>>1))
	g.Set(Point{2, 0}, 1)
	defer func() {
		if recover() == nil {
			t.Fatal("expected cost overflow panic")
		}
	}()
	g.Dijkstra(Point{}, func(n int) (int, bool) { return n, true }, nil)
}

func TestDijkstraSkipsOverflowingWorseRoute(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	next := func(n int) []Edge[int] {
		switch n {
		case 0:
			return []Edge[int]{{1, maxInt}, {2, 1}}
		case 2:
			return []Edge[int]{{1, maxInt}}
		}
		return nil
	}
	dist, _, _ := Dijkstra([]int{0}, next, nil)
	if dist[1] != maxInt {
		t.Fatalf("cost = %d, want %d", dist[1], maxInt)
	}
}

func TestGridSearchWithCallbacks(t *testing.T) {
	g := ParseGrid(".#\n#.", func(r rune) rune { return r })
	start, end := Point{0, 0}, Point{1, 1}
	next := func(p Point) []Point {
		var out []Point
		for _, q := range g.Neighbors(p, Dirs8) {
			if g.At(q) != '#' {
				out = append(out, q)
			}
		}
		return out
	}
	if got := g.ReachWith(start, next, -1)[end]; got != 1 {
		t.Fatalf("ReachWith end = %d, want 1", got)
	}
	if got := g.PathWith(start, Is(end), next); !slices.Equal(got, []Point{start, end}) {
		t.Fatalf("PathWith = %v", got)
	}
	// Callbacks can also describe movement outside the finite grid.
	outside := Point{-1, 0}
	unbounded := func(p Point) []Point {
		if p == start {
			return []Point{outside}
		}
		return nil
	}
	if got := g.ReachWith(start, unbounded, -1)[outside]; got != 1 {
		t.Fatalf("ReachWith outside = %d, want 1", got)
	}
}

func TestGridDijkstraWithHeightCosts(t *testing.T) {
	g := ParseGrid("099\n012", func(r rune) int { return int(r - '0') })
	start, end := Point{0, 0}, Point{2, 1}
	next := func(p Point) []Edge[Point] {
		var out []Edge[Point]
		for _, q := range g.Neighbors(p, Dirs4) {
			cost := 1 + max(0, g.At(q)-g.At(p))
			out = append(out, Edge[Point]{To: q, Cost: cost})
		}
		return out
	}
	dist, last, ok := g.DijkstraWith(start, next, Is(end))
	if !ok || last != end || dist[end] != 5 {
		t.Fatalf("DijkstraWith = (%v, %v, %t), want end cost 5", dist, last, ok)
	}
}

func TestGridSearchWithInvalidCallbacks(t *testing.T) {
	g := NewGrid[int](1, 1)
	for _, tt := range []struct {
		name string
		call func()
	}{
		{"reach nil", func() { g.ReachWith(Point{}, nil, -1) }},
		{"path nil next", func() { g.PathWith(Point{}, Is(Point{}), nil) }},
		{"path nil goal", func() { g.PathWith(Point{}, nil, func(Point) []Point { return nil }) }},
		{"dijkstra nil", func() { g.DijkstraWith(Point{}, nil, nil) }},
		{"outside start", func() { g.ReachWith(Point{-1, 0}, func(Point) []Point { return nil }, -1) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call()
		})
	}
}
