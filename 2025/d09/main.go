package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	var pts []kit.Point
	for _, l := range kit.IntLines() {
		pts = append(pts, kit.Point{X: l[0], Y: l[1]})
	}
	n := len(pts)
	// an edge as spans on each axis (it is axis-aligned, so one of them is a point)
	edge := func(i int) (x, y kit.Span) {
		a, b := pts[i], pts[(i+1)%n]
		return kit.Span{Lo: min(a.X, b.X), Hi: max(a.X, b.X)}, kit.Span{Lo: min(a.Y, b.Y), Hi: max(a.Y, b.Y)}
	}
	// strict interior overlap of two spans
	cross := func(a, b kit.Span) bool { return max(a.Lo, b.Lo) < min(a.Hi, b.Hi) }

	// is the rectangle's centre inside the polygon (coordinates doubled to stay integral)
	inside := func(cx, cy int) bool {
		in := false
		for i := 0; i < n; i++ {
			x, y := edge(i)
			if x.Lo == x.Hi && x.Lo*2 > cx && y.Lo*2 <= cy && cy < y.Hi*2 {
				in = !in
			}
		}
		return in
	}
	valid := func(rx, ry kit.Span) bool {
		for i := 0; i < n; i++ {
			ex, ey := edge(i)
			// the edge passes through the interior iff it strictly overlaps on both axes
			if (ex.Lo == ex.Hi && rx.Lo < ex.Lo && ex.Lo < rx.Hi && cross(ey, ry)) ||
				(ey.Lo == ey.Hi && ry.Lo < ey.Lo && ey.Lo < ry.Hi && cross(ex, rx)) {
				return false
			}
		}
		return inside(rx.Lo+rx.Hi, ry.Lo+ry.Hi)
	}
	var p1, p2 int
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a, b := pts[i], pts[j]
			rx := kit.Span{Lo: min(a.X, b.X), Hi: max(a.X, b.X)}
			ry := kit.Span{Lo: min(a.Y, b.Y), Hi: max(a.Y, b.Y)}
			area := rx.Len() * ry.Len()
			p1 = max(p1, area)
			if area > p2 && valid(rx, ry) {
				p2 = area
			}
		}
	}
	kit.P1(p1)
	kit.P2(p2)
}
