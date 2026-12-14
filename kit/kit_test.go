package kit

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSearchBasics(t *testing.T) {
	g := ParseGrid("S.#\n..#\n#.E", func(r rune) rune { return r })
	s := g.Find(Is('S'))
	e := g.Find(Is('E'))
	next := func(p Point) []Point {
		var out []Point
		for _, q := range g.Neighbors(p, Dirs4) {
			if g.At(q) != '#' {
				out = append(out, q)
			}
		}
		return out
	}
	if d := Reach([]Point{s}, next, -1)[e]; d != 4 {
		t.Fatalf("reach %d", d)
	}
	if p := Path([]Point{s}, next, func(p Point) bool { return p == e }); len(p) != 5 || p[0] != s || p[4] != e {
		t.Fatalf("path %v", p)
	}
}

func TestOutside(t *testing.T) {
	g := ParseGrid("ab\ncd", func(r rune) rune { return r })
	if g.At(Point{2, 0}) != 0 || g.At(Point{-1, 1}) != 0 || g.At(Point{0, 2}) != 0 {
		t.Fatal("out of bounds should return Out, not wrap into a neighbouring row")
	}
	g.Out = '#'
	if g.At(Point{2, 0}) != '#' || g.At(Point{1, 1}) != 'd' {
		t.Fatal("Out")
	}
	if g.Wrap(Point{-1, -1}) != 'd' || g.Wrap(Point{2, 3}) != 'c' {
		t.Fatal("Wrap")
	}
}

func TestGridTransforms(t *testing.T) {
	g := ParseGrid("ab\ncd\nef", func(r rune) rune { return r })
	g.Out = '#'
	for _, tt := range []struct {
		name string
		got  *Grid[rune]
		w, h int
		want string
	}{
		{"copy", g.Copy(), 2, 3, "abcdef"},
		{"transpose", g.Transpose(), 3, 2, "acebdf"},
		{"clockwise", g.RotateCW(), 3, 2, "ecafdb"},
		{"counterclockwise", g.RotateCCW(), 3, 2, "bdface"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got.W != tt.w || tt.got.H != tt.h || string(tt.got.Cells) != tt.want || tt.got.Out != '#' {
				t.Fatalf("got %dx%d %q Out=%q", tt.got.W, tt.got.H, string(tt.got.Cells), tt.got.Out)
			}
			tt.got.Set(Point{0, 0}, 'x')
			if g.At(Point{0, 0}) != 'a' {
				t.Fatal("transform changed original grid")
			}
		})
	}
}

func TestGridTransformsEmpty(t *testing.T) {
	for _, size := range []Point{{0, 0}, {0, 3}, {3, 0}} {
		g := NewGrid[int](size.X, size.Y)
		g.Out = -1
		if got := g.Copy(); got.W != size.X || got.H != size.Y || len(got.Cells) != 0 || got.Out != -1 {
			t.Fatalf("copy of %v = %dx%d, %v, Out %d", size, got.W, got.H, got.Cells, got.Out)
		}
		for _, got := range []*Grid[int]{g.Transpose(), g.RotateCW(), g.RotateCCW()} {
			if got.W != size.Y || got.H != size.X || len(got.Cells) != 0 || got.Out != -1 {
				t.Fatalf("transform of %v = %dx%d, %v, Out %d", size, got.W, got.H, got.Cells, got.Out)
			}
		}

	}
}

func TestGridCopyReferenceValues(t *testing.T) {
	n := 1
	g := NewGrid[*int](1, 1)
	g.Set(Point{}, &n)
	copy := g.Copy()
	*copy.At(Point{}) = 2
	if *g.At(Point{}) != 2 {
		t.Fatal("Copy should copy cell values by assignment")
	}
	copy.Set(Point{}, nil)
	if g.At(Point{}) == nil {
		t.Fatal("Copy should have independent cell storage")
	}
}

func TestPointManhattan(t *testing.T) {
	if d := (Point{-2, 3}).Manhattan(Point{4, -1}); d != 10 {
		t.Fatalf("Manhattan distance = %d, want 10", d)
	}
}

func TestPointHelpers(t *testing.T) {
	p := Point{1, 2}
	if d := p.Distance(Point{4, 6}); d != 5 {
		t.Fatalf("Distance = %v, want 5", d)
	}
	for _, tt := range []struct {
		p    Point
		want bool
	}{
		{Point{0, 0}, true},
		{Point{2, 3}, true},
		{Point{3, 2}, false},
		{Point{1, 1}, true},
	} {
		if got := tt.p.InRect(Point{2, 3}, Point{0, 0}); got != tt.want {
			t.Errorf("%v.InRect((2,3), (0,0)) = %t, want %t", tt.p, got, tt.want)
		}
	}
	if got, want := p.Neighbors4(), []Point{{2, 2}, {1, 3}, {0, 2}, {1, 1}}; !slices.Equal(got, want) {
		t.Errorf("Neighbors4 = %v, want %v", got, want)
	}
	if got, want := p.Neighbors8(), []Point{{2, 2}, {2, 3}, {1, 3}, {0, 3}, {0, 2}, {0, 1}, {1, 1}, {2, 1}}; !slices.Equal(got, want) {
		t.Errorf("Neighbors8 = %v, want %v", got, want)
	}
}

func TestAStar(t *testing.T) {
	next := func(s string) []Edge[string] {
		switch s {
		case "start":
			return []Edge[string]{{To: "b", Cost: 2}, {To: "c", Cost: 4}}
		case "b":
			return []Edge[string]{{To: "goal", Cost: 4}}
		case "c":
			return []Edge[string]{{To: "goal", Cost: 1}}
		default:
			return nil
		}
	}

	heuristic := func(s string) int {
		switch s {
		case "start":
			return 5
		case "b":
			return 4
		case "c":
			return 1
		default:
			return 0
		}
	}
	dist, last, ok := AStar([]string{"start"}, next, func(s string) bool { return s == "goal" }, heuristic)
	if !ok || last != "goal" || dist["goal"] != 5 {
		t.Fatalf("AStar = (%v, %q, %t), want goal cost 5", dist, last, ok)
	}
	if _, settled := dist["b"]; settled {
		t.Fatalf("AStar settled unnecessary state b: %v", dist)
	}
}

func TestGCDAndLCM(t *testing.T) {
	minInt := -int(^uint(0)>>1) - 1
	for _, tt := range []struct {
		a, b     int
		gcd, lcm int
	}{
		{12, 18, 6, 36},
		{-12, 18, 6, 36},
		{-12, -18, 6, 36},
		{0, 0, 0, 0},
		{0, -7, 7, 0},
	} {
		if got := GCD(tt.a, tt.b); got != tt.gcd {
			t.Errorf("GCD(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.gcd)
		}
		if got := LCM(tt.a, tt.b); got != tt.lcm {
			t.Errorf("LCM(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.lcm)
		}
	}
	if got := GCD(minInt, 2); got != 2 {
		t.Errorf("GCD(minInt, 2) = %d, want 2", got)
	}
	if got := LCM(minInt, 0); got != 0 {
		t.Errorf("LCM(minInt, 0) = %d, want 0", got)
	}
}

func TestGCDAndLCMOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for _, tt := range []struct {
		name string
		call func()
	}{
		{"GCD", func() { GCD(minInt, 0) }},
		{"LCM minimum", func() { LCM(minInt, 1) }},
		{"LCM product", func() { LCM(maxInt, 2) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected overflow panic")
				}
			}()
			tt.call()
		})
	}
}

func TestWalk(t *testing.T) {
	graph := map[string][]string{
		"s": {"a", "b"}, "a": {"x"}, "b": {"x"}, "x": {"end"}, "end": {"later"},
	}
	got := Walk([]string{"s", "s"}, func(s string) []string { return graph[s] },
		func(s string) string { return s },
		func(path, from, to string) (string, bool) { return path + to, from != "a" || to != "x" },
		func(s, path string) bool { return s == "end" })
	if got["end"] != "sbxend" {
		t.Fatalf("Walk path = %q, want sbxend", got["end"])
	}
	if _, ok := got["later"]; ok {
		t.Fatal("Walk continued after stop")
	}
}

func TestBest(t *testing.T) {
	graph := map[string][]string{
		"s": {"a", "b", "skip"}, "a": {"end"}, "b": {"a", "end"},
	}
	cost := map[string]int{"sa": 5, "sb": 1, "ba": 1, "bend": 10, "aend": 1}
	got := Best([]string{"s"}, func(s string) []string { return graph[s] },
		func(string) int { return 0 },
		func(acc int, from, to string) (int, bool) { return acc + cost[from+to], to != "skip" },
		func(s string, _ int) bool { return s == "end" })
	if got["end"] != 3 || got["a"] != 2 {
		t.Fatalf("Best = %v, want end cost 3 and a cost 2", got)
	}
	if _, ok := got["skip"]; ok {
		t.Fatal("Best did not prune skip")
	}
}

func TestBestRejectsDecreasingCost(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected decreasing cost to panic")
		}
	}()
	Best([]int{0}, func(int) []int { return []int{1} }, func(int) int { return 1 },
		func(int, int, int) (int, bool) { return 0, true }, nil)
}

func TestBestEqualCostsFollowDiscoveryOrder(t *testing.T) {
	got := Best([]string{"s"}, func(s string) []string {
		if s == "s" {
			return []string{"a", "b"}
		}
		return nil
	}, func(string) int { return 0 },
		func(acc int, _, _ string) (int, bool) { return acc + 1, true },
		func(s string, _ int) bool { return s == "a" })
	if _, ok := got["b"]; ok {
		t.Fatal("Best settled b before earlier-discovered a")
	}
	if _, ok := got["a"]; !ok {
		t.Fatal("Best did not settle a")
	}
}

func TestTrace(t *testing.T) {
	graph := map[string][]Edge[string]{
		"s": {{"a", 0}, {"high", 3}},
		"a": {{"s", 0}, {"b", 0}},
		"b": {{"a", 0}, {"low", 1}},
	}
	next := func(s string) []Edge[string] { return graph[s] }
	costs, _, _ := Dijkstra([]string{"s"}, next, nil)
	route := Trace([]string{"s"}, costs, next, func(s string) bool { return s == "high" || s == "low" })
	if want := []string{"s", "a", "b", "low"}; !slices.Equal(route, want) {
		t.Fatalf("Trace = %v, want %v", route, want)
	}
	if got := Trace([]string{"s"}, costs, next, func(s string) bool { return s == "missing" }); got != nil {
		t.Fatalf("Trace unreachable = %v, want nil", got)
	}
	if got := Trace([]string{"s"}, costs, next, func(s string) bool { return s == "s" }); !slices.Equal(got, []string{"s"}) {
		t.Fatalf("Trace start = %v, want [s]", got)
	}
	costs, _, _ = AStar([]string{"other", "s"}, next, func(s string) bool { return s == "low" }, func(string) int { return 0 })
	if got := Trace([]string{"other", "s"}, costs, next, func(s string) bool { return s == "low" }); !slices.Equal(got, []string{"s", "a", "b", "low"}) {
		t.Fatalf("Trace from AStar = %v", got)
	}
}

func TestDijkstraAll(t *testing.T) {
	// s->a->e and s->b->e tie at 2; s->c->e costs 5
	g := map[string][]Edge[string]{
		"s": {{"a", 1}, {"b", 1}, {"c", 1}},
		"a": {{"e", 1}}, "b": {{"e", 1}}, "c": {{"e", 4}},
	}
	next := func(s string) []Edge[string] { return g[s] }
	dist, preds, goals := DijkstraAll([]string{"s"}, next, func(s string) bool { return s == "e" })
	if len(goals) != 1 || dist["e"] != 2 || len(preds["e"]) != 2 {
		t.Fatalf("dist=%v preds=%v goals=%v", dist, preds, goals)
	}
	on := Back(preds, goals)
	if len(on) != 4 || on["c"] {
		t.Fatalf("Back = %v, want s,a,b,e", on)
	}
	if _, _, goals := DijkstraAll([]string{"e"}, next, func(s string) bool { return s == "s" }); len(goals) != 0 {
		t.Fatalf("unreachable goals = %v", goals)
	}
}

func TestIterate(t *testing.T) {
	step := func(n int) int { return (n*n + 1) % 17 }
	want := 3
	for i := 0; i < 1000; i++ {
		want = step(want)
	}
	if got := Iterate(3, step, 1000); got != want {
		t.Fatalf("Iterate = %d, want %d", got, want)
	}
	const big = 1_000_000_000_000
	if got := Iterate(0, func(n int) int { return (n + 1) % 7 }, big); got != big%7 {
		t.Fatalf("Iterate big = %d, want %d", got, big%7)
	}
}

func TestCycle(t *testing.T) {
	// 0,1,2,3,4,5,3,4,5,... : tail 3, cycle 3
	mu, lam := Cycle(0, func(n int) int {
		if n == 5 {
			return 3
		}
		return n + 1
	})
	if mu != 3 || lam != 3 {
		t.Fatalf("Cycle = %d,%d want 3,3", mu, lam)
	}
}

func TestMemo(t *testing.T) {
	calls := 0
	fib := Memo(func(self func(int) int, n int) int {
		calls++
		if n < 2 {
			return n
		}
		return self(n-1) + self(n-2)
	})
	if got := fib(80); got != 23416728348467685 || calls != 81 {
		t.Fatalf("fib(80) = %d after %d calls", got, calls)
	}
}

func TestInputCRLF(t *testing.T) {
	f := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(f, []byte("a\r\nb\r\n\r\nc\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := opt.input
	opt.input = f
	defer func() { opt.input = old }()
	if got := Input(); got != "a\nb\n\nc" {
		t.Fatalf("Input = %q", got)
	}
}
