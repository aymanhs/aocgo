package main

import "aymanhs/aocgo/kit"

type sensor struct{ x, y, r int }

func main() {
	kit.Init()
	defer kit.Done()

	var ss []sensor
	beacons := map[kit.Point]bool{}
	for _, l := range kit.IntLines() {
		ss = append(ss, sensor{l[0], l[1], kit.Abs(l[0]-l[2]) + kit.Abs(l[1]-l[3])})
		beacons[kit.Point{X: l[2], Y: l[3]}] = true
	}
	row := func(y int) []kit.Span {
		var sp []kit.Span
		for _, s := range ss {
			if w := s.r - kit.Abs(s.y-y); w >= 0 {
				sp = append(sp, kit.Span{Lo: s.x - w, Hi: s.x + w})
			}
		}
		return kit.MergeSpans(sp)
	}
	const y = 2_000_000
	n := 0
	for _, s := range row(y) {
		n += s.Len()
	}
	for b := range beacons {
		if b.Y == y {
			n--
		}
	}
	kit.P1(n)

	const size = 4_000_000
	for y := 0; y <= size; y++ {
		x := 0
		for _, s := range row(y) {
			if s.Lo > x {
				break
			}
			x = max(x, s.Hi+1)
		}
		if x <= size {
			kit.P2(x*size + y)
			return
		}
	}
	panic("no gap")
}
