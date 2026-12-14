package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	// the track is a single path: step counts from the start are all we need
	dist := g.Reach(g.Find(kit.Is('S')), func(r rune) bool { return r != '#' }, -1)
	cheats := func(maxLen int) int {
		n := 0
		for p, d := range dist {
			for dy := -maxLen; dy <= maxLen; dy++ {
				for dx := -maxLen + kit.Abs(dy); dx <= maxLen-kit.Abs(dy); dx++ {
					q := kit.Point{X: p.X + dx, Y: p.Y + dy}
					if e, ok := dist[q]; ok && e-d-kit.Abs(dx)-kit.Abs(dy) >= 100 {
						n++
					}
				}
			}
		}
		return n
	}
	kit.P1(cheats(2))
	kit.P2(cheats(20))
}
