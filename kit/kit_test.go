package kit

import "testing"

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
